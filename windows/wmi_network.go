import (
    "github.com/go-ole/go-ole"
    "github.com/go-ole/go-ole/oleutil"
)

func SetIPWithWMI(interfaceName, ipAddress, subnetMask string) error {
    // Инициализация COM
    ole.CoInitialize(0)
    defer ole.CoUninitialize()

    unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
    if err != nil {
        return err
    }
    defer unknown.Release()

    wmi, err := unknown.QueryInterface(ole.IID_IDispatch)
    if err != nil {
        return err
    }
    defer wmi.Release()

    // Подключаемся к WMI
    serviceRaw, err := oleutil.CallMethod(wmi, "ConnectServer", nil, "root\\cimv2")
    if err != nil {
        return err
    }
    service := serviceRaw.ToIDispatch()
    defer service.Release()

    // Находим сетевой адаптер
    query := fmt.Sprintf("SELECT * FROM Win32_NetworkAdapterConfiguration WHERE Description='%s'", interfaceName)
    resultRaw, err := oleutil.CallMethod(service, "ExecQuery", query)
    if err != nil {
        return err
    }
    result := resultRaw.ToIDispatch()
    defer result.Release()

    countVar, err := oleutil.GetProperty(result, "Count")
    if err != nil {
        return err
    }
    count := int(countVar.Val)

    if count == 0 {
        return fmt.Errorf("interface not found: %s", interfaceName)
    }

    // Получаем первый адаптер
    itemRaw, err := oleutil.CallMethod(result, "ItemIndex", 0)
    if err != nil {
        return err
    }
    item := itemRaw.ToIDispatch()
    defer item.Release()

    // Устанавливаем статический IP
    _, err = oleutil.CallMethod(item, "EnableStatic", []string{ipAddress}, []string{subnetMask})
    if err != nil {
        return err
    }

    return nil
}