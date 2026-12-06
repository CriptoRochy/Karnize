package deviceroute

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
)

const (
	filterPersistent   = 0x1
	filterBootTime     = 0x2
	clearActionRight   = 0x8
	sublayerPersistent = 0x1
)

var wfp = windows.NewLazySystemDLL("fwpuclnt.dll")

type displayData struct{ Name, Description *uint16 }
type byteBlob struct {
	Size uint32
	Data *byte
}
type filterValue struct {
	Type  uint32
	Value uintptr
}
type filterCondition struct {
	Field wf.FieldID
	Match wf.MatchType
	Value filterValue
}
type filterAction struct {
	Type wf.Action
	Key  windows.GUID
}

type nativeSublayer struct {
	Key          wf.SublayerID
	Display      displayData
	Flags        uint32
	Provider     *windows.GUID
	ProviderData byteBlob
	Weight       uint16
}

// FWPM_FILTER0 on Windows x64 and ARM64. The context union is 16 bytes
// and is aligned like its UINT64 member.
type nativeFilter struct {
	Key             wf.RuleID
	Display         displayData
	Flags           uint32
	Provider        *windows.GUID
	ProviderData    byteBlob
	Layer           wf.LayerID
	Sublayer        wf.SublayerID
	Weight          filterValue
	ConditionCount  uint32
	Conditions      *filterCondition
	Action          filterAction
	Context         [2]uint64
	Reserved        *windows.GUID
	ID              uint64
	EffectiveWeight filterValue
}

//go:uintptrescapes
func wfpCall(name string, args ...uintptr) error {
	proc := wfp.NewProc(name)
	if err := proc.Find(); err != nil {
		return err
	}
	result, _, _ := proc.Call(args...)
	if result != 0 {
		return fmt.Errorf("%s: %w", name, syscall.Errno(result))
	}
	return nil
}

// basePolicy commits all boot-time and persistent rules together. The same
// operation with commit=false validates the configuration without installing it.
func basePolicy(layer wf.SublayerID, install, commit bool) error {
	return basePolicyWithRules(layer, policyFilters(layer), install, commit)
}

func basePolicyWithRules(layer wf.SublayerID, rules []nativeFilter, install, commit bool) error {
	var engine windows.Handle
	if err := wfpCall("FwpmEngineOpen0", 0, 10, 0, 0, uintptr(unsafe.Pointer(&engine))); err != nil {
		return err
	}
	defer wfpCall("FwpmEngineClose0", uintptr(engine))
	if err := wfpCall("FwpmTransactionBegin0", uintptr(engine), 0); err != nil {
		return err
	}
	defer wfpCall("FwpmTransactionAbort0", uintptr(engine))

	return applyPolicyRules(engine, layer, rules, install, commit)
}

func policyFilters(layer wf.SublayerID) []nativeFilter {
	name := windows.StringToUTF16Ptr("Karnize device policy")
	var rules []nativeFilter
	for i, l := range layers {
		key := policyID(layer, i+1)
		rules = append(rules, nativeFilter{Key: key, Display: displayData{Name: name}, Flags: filterPersistent | clearActionRight, Layer: l, Sublayer: layer, Action: filterAction{Type: wf.ActionBlock}})
	}
	for i, l := range []wf.LayerID{wf.LayerOutboundIPPacketV4, wf.LayerOutboundIPPacketV6} {
		rules = append(rules, nativeFilter{Key: policyID(layer, len(layers)+i+1), Display: displayData{Name: name}, Flags: filterBootTime | clearActionRight, Layer: l, Sublayer: layer, Action: filterAction{Type: wf.ActionBlock}})
	}

	return rules
}

func applyPolicyRules(engine windows.Handle, layer wf.SublayerID, rules []nativeFilter, install, commit bool) error {
	name := windows.StringToUTF16Ptr("Karnize device policy")

	switch {
	case install:
		sl := nativeSublayer{Key: layer, Display: displayData{Name: name}, Flags: sublayerPersistent, Weight: deviceSublayerWeight}
		err := wfpCall("FwpmSubLayerAdd0", uintptr(engine), uintptr(unsafe.Pointer(&sl)), 0)
		runtime.KeepAlive(&sl)
		if err := ensure(err); err != nil {
			return err
		}
		for i := range rules {
			err := wfpCall("FwpmFilterAdd0", uintptr(engine), uintptr(unsafe.Pointer(&rules[i])), 0, 0)
			runtime.KeepAlive(rules)
			if err := ensure(err); err != nil {
				return err
			}
		}
	default:
		for i := range rules {
			err := wfpCall("FwpmFilterDeleteByKey0", uintptr(engine), uintptr(unsafe.Pointer(&rules[i].Key)))
			runtime.KeepAlive(rules)
			if err != nil && !errors.Is(err, syscall.Errno(windows.FWP_E_FILTER_NOT_FOUND)) {
				return err
			}
		}
		err := wfpCall("FwpmSubLayerDeleteByKey0", uintptr(engine), uintptr(unsafe.Pointer(&layer)))
		runtime.KeepAlive(&layer)
		if err != nil && !errors.Is(err, syscall.Errno(windows.FWP_E_SUBLAYER_NOT_FOUND)) {
			return err
		}
	}
	if !commit {
		return nil
	}
	return wfpCall("FwpmTransactionCommit0", uintptr(engine))
}

// auditPolicy reads only Karnize's known filter IDs and validates their scope.
func auditPolicy() (int, int, error) {
	var engine windows.Handle
	if err := wfpCall("FwpmEngineOpen0", 0, 10, 0, 0, uintptr(unsafe.Pointer(&engine))); err != nil {
		return 0, 0, err
	}
	defer wfpCall("FwpmEngineClose0", uintptr(engine))
	var active, boot int
	for _, expected := range policyFilters(sublayer) {
		var installed *nativeFilter
		err := wfpCall("FwpmFilterGetByKey0", uintptr(engine), uintptr(unsafe.Pointer(&expected.Key)), uintptr(unsafe.Pointer(&installed)))
		if errors.Is(err, syscall.Errno(windows.FWP_E_FILTER_NOT_FOUND)) {
			continue
		}
		if err != nil {
			return 0, 0, err
		}
		if installed == nil {
			return 0, 0, errors.New("empty WFP filter record")
		}
		matches := installed.Action.Type == expected.Action.Type && installed.Flags&expected.Flags == expected.Flags &&
			installed.Layer == expected.Layer && installed.Sublayer == expected.Sublayer && installed.ConditionCount == 0
		wfp.NewProc("FwpmFreeMemory0").Call(uintptr(unsafe.Pointer(&installed)))
		runtime.KeepAlive(&installed)
		if !matches {
			return 0, 0, errors.New("unexpected Karnize WFP filter attributes")
		}
		if expected.Flags&filterBootTime != 0 {
			boot++
		} else {
			active++
		}
	}
	return active, boot, nil
}
