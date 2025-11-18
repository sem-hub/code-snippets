func configureNetworkWithWMI(adapterName, ip, mask string) error {
    ole.CoInitialize(0)
    defer ole.CoUninitialize()

    wmi, err := connectToWMI()
    if err != nil {
        return err
    }
    defer wmi.Release()

    // Находим адаптер по описанию
    query := fmt.Sprintf("SELECT * FROM Win32_NetworkAdapter WHERE Description='%s'", adapterName)
    adapters, err := executeWMIQuery(wmi, query)
    if err != nil {
        return err
    }
    defer adapters.Release()

    count := getResultCount(adapters)
    if count == 0 {
        return fmt.Errorf("adapter not found: %s", adapterName)
    }

    adapter := getItemByIndex(adapters, 0)
    defer adapter.Release()

    // Получаем конфигурацию адаптера
    adapterConfig, err := getAdapterConfiguration(wmi, adapter)
    if err != nil {
        return err
    }
    defer adapterConfig.Release()

    // Включаем статический IP
    return enableStaticIP(adapterConfig, ip, mask)
}

func getAdapterConfiguration(wmi, adapter *ole.IDispatch) (*ole.IDispatch, error) {
    // Получаем Index адаптера
    index, err := oleutil.GetProperty(adapter, "Index")
    if err != nil {
        return nil, err
    }

    // Ищем конфигурацию по Index
    query := fmt.Sprintf("SELECT * FROM Win32_NetworkAdapterConfiguration WHERE Index=%d", int(index.Val))
    configs, err := executeWMIQuery(wmi, query)
    if err != nil {
        return nil, err
    }

    count := getResultCount(configs)
    if count == 0 {
        configs.Release()
        return nil, fmt.Errorf("configuration not found for adapter index %d", int(index.Val))
    }

    config := getItemByIndex(configs, 0)
    configs.Release()

    return config, nil
}

func enableStaticIP(adapterConfig *ole.IDispatch, ip, mask string) error {
    // Устанавливаем статический IP
    result, err := oleutil.CallMethod(adapterConfig, "EnableStatic", []string{ip}, []string{mask})
    if err != nil {
        return err
    }
    result.Clear()

    fmt.Printf("Successfully set IP: %s/%s\n", ip, mask)
    return nil
}