func getComputerInfo(wmi *ole.IDispatch) {
    query := "SELECT * FROM Win32_ComputerSystem"
    result, err := executeWMIQuery(wmi, query)
    if err != nil {
        return
    }
    defer result.Release()

    count := getResultCount(result)
    if count == 0 {
        return
    }

    item := getItemByIndex(result, 0)
    defer item.Release()

    name, _ := oleutil.GetProperty(item, "Name")
    manufacturer, _ := oleutil.GetProperty(item, "Manufacturer")
    model, _ := oleutil.GetProperty(item, "Model")
    totalMemory, _ := oleutil.GetProperty(item, "TotalPhysicalMemory")

    fmt.Printf("Computer: %s\n", name.ToString())
    fmt.Printf("Manufacturer: %s\n", manufacturer.ToString())
    fmt.Printf("Model: %s\n", model.ToString())
    fmt.Printf("Memory: %s bytes\n", totalMemory.ToString())
}