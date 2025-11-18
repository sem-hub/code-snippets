package main

import (
    "fmt"
    "log"

    "github.com/go-ole/go-ole"
    "github.com/go-ole/go-ole/oleutil"
)

func main() {
    // Инициализация COM
    ole.CoInitialize(0)
    defer ole.CoUninitialize()

    // Подключение к WMI
    wmi, err := connectToWMI()
    if err != nil {
        log.Fatal(err)
    }
    defer wmi.Release()

    // Примеры запросов
    getComputerInfo(wmi)
    getNetworkAdapters(wmi)
    getProcesses(wmi)
}

func connectToWMI() (*ole.IDispatch, error) {
    unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
    if err != nil {
        return nil, err
    }
    defer unknown.Release()

    wmi, err := unknown.QueryInterface(ole.IID_IDispatch)
    if err != nil {
        return nil, err
    }

    // Подключаемся к пространству имен root/cimv2
    serviceRaw, err := oleutil.CallMethod(wmi, "ConnectServer", nil, "root/cimv2")
    if err != nil {
        wmi.Release()
        return nil, err
    }

    return serviceRaw.ToIDispatch(), nil
}