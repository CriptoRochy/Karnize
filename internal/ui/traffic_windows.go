package ui

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

func readTraffic() []nicCounters {
	var table *windows.MibIfTable2
	if windows.GetIfTable2Ex(windows.MibIfTableNormal, &table) != nil {
		return nil
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	var result []nicCounters
	for _, row := range unsafe.Slice(&table.Table[0], table.NumEntries) {
		// HardwareInterface excludes virtual tunnel adapters to avoid double counting.
		if row.InterfaceAndOperStatusFlags&1 == 0 || row.OperStatus != 1 {
			continue
		}
		result = append(result, nicCounters{row.InterfaceLuid, windows.UTF16ToString(row.Alias[:]), row.InOctets, row.OutOctets})
	}
	return result
}
