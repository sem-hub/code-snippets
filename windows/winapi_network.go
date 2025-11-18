package main

import (
    "fmt"
    "log"
    "net"
    "syscall"
    "unsafe"

    "golang.org/x/sys/windows"
)

var (
    iphlpapi = windows.NewLazySystemDLL("iphlpapi.dll")
    kernel32 = windows.NewLazySystemDLL("kernel32.dll")

    // Функции из iphlpapi
    addIPAddress    = iphlpapi.NewProc("AddIPAddress")
    deleteIPAddress = iphlpapi.NewProc("DeleteIPAddress")
    getAdapterInfo  = iphlpapi.NewProc("GetAdaptersInfo")
)

// Структуры для WinAPI
type IPAddrString struct {
    Next    *IPAddrString
    IPAddr  [16]byte
    IPMask  [16]byte
    Context uint32
}

type IPAdapterInfo struct {
    Next                *IPAdapterInfo
    ComboIndex          uint32
    AdapterName         [syscall.MAX_ADAPTER_NAME_LENGTH + 4]byte
    Description         [syscall.MAX_ADAPTER_DESCRIPTION_LENGTH + 4]byte
    AddressLength       uint32
    Address             [syscall.MAX_ADAPTER_ADDRESS_LENGTH]byte
    Index               uint32
    Type                uint32
    DhcpEnabled         uint32
    CurrentIPAddress    *IPAddrString
    IPAddressList       IPAddrString
    GatewayList         IPAddrString
    DhcpServer          IPAddrString
    HaveWins            bool
    PrimaryWinsServer   IPAddrString
    SecondaryWinsServer IPAddrString
    LeaseObtained       uint32
    LeaseExpires        uint32
}

// AddIPAddress добавляет статический IP адрес к интерфейсу
func AddIPAddress(ip net.IP, mask net.IPMask, interfaceIndex uint32) (uint32, error) {
    var nteContext, nteInstance uint32

    ipAddr := ipToUint32(ip)
    subnetMask := maskToUint32(mask)

    ret, _, _ := addIPAddress.Call(
        uintptr(ipAddr),
        uintptr(subnetMask),
        uintptr(interfaceIndex),
        uintptr(unsafe.Pointer(&nteContext)),
        uintptr(unsafe.Pointer(&nteInstance)),
    )

    if ret != 0 {
        return 0, fmt.Errorf("AddIPAddress failed with error: 0x%X", ret)
    }

    return nteContext, nil
}

// DeleteIPAddress удаляет IP адрес
func DeleteIPAddress(nteContext uint32) error {
    ret, _, _ := deleteIPAddress.Call(uintptr(nteContext))
    if ret != 0 {
        return fmt.Errorf("DeleteIPAddress failed with error: 0x%X", ret)
    }
    return nil
}

// GetAdapterIndex получает индекс интерфейса по имени
func GetAdapterIndex(adapterName string) (uint32, error) {
    var index uint32
    
    adapterNamePtr, err := syscall.UTF16PtrFromString(adapterName)
    if err != nil {
        return 0, err
    }

    // Используем GetAdapterIndex из iphlpapi
    getAdapterIndex := iphlpapi.NewProc("GetAdapterIndex")
    ret, _, _ := getAdapterIndex.Call(
        uintptr(unsafe.Pointer(adapterNamePtr)),
        uintptr(unsafe.Pointer(&index)),
    )

    if ret != 0 {
        return 0, fmt.Errorf("GetAdapterIndex failed: 0x%X", ret)
    }

    return index, nil
}

// Вспомогательные функции
func ipToUint32(ip net.IP) uint32 {
    ip = ip.To4()
    return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func maskToUint32(mask net.IPMask) uint32 {
    if len(mask) < 4 {
        return 0
    }
    return uint32(mask[0])<<24 | uint32(mask[1])<<16 | uint32(mask[2])<<8 | uint32(mask[3])
}