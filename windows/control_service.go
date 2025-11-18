func controlService(serviceName, action string) error {
    wmi := connectToWMI()
    defer wmi.Release()

    query := fmt.Sprintf("SELECT * FROM Win32_Service WHERE Name='%s'", serviceName)
    services, _ := executeWMIQuery(wmi, query)
    defer services.Release()

    count := getResultCount(services)
    if count == 0 {
        return fmt.Errorf("service not found: %s", serviceName)
    }

    service := getItemByIndex(services, 0)
    defer service.Release()

    var result *ole.VARIANT
    var err error

    switch action {
    case "start":
        result, err = oleutil.CallMethod(service, "StartService")
    case "stop":
        result, err = oleutil.CallMethod(service, "StopService")
    case "restart":
        result, err = oleutil.CallMethod(service, "RestartService")
    default:
        return fmt.Errorf("unknown action: %s", action)
    }

    if err != nil {
        return err
    }
    result.Clear()

    return nil
}