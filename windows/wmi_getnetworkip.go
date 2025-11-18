func listNetworkAdapters() {
    wmi := connectToWMI()
    defer wmi.Release()

    query := `
        SELECT 
            Description, 
            MACAddress,
            NetConnectionID,
            AdapterType,
            Speed
        FROM Win32_NetworkAdapter 
        WHERE PhysicalAdapter = TRUE
    `
    
    adapters, _ := executeWMIQuery(wmi, query)
    defer adapters.Release()

    count := getResultCount(adapters)
    for i := 0; i < count; i++ {
        adapter := getItemByIndex(adapters, i)
        defer adapter.Release()

        desc, _ := oleutil.GetProperty(adapter, "Description")
        mac, _ := oleutil.GetProperty(adapter, "MACAddress")
        connID, _ := oleutil.GetProperty(adapter, "NetConnectionID")
        speed, _ := oleutil.GetProperty(adapter, "Speed")

        fmt.Printf("Adapter: %s\n", desc.ToString())
        fmt.Printf("  MAC: %s, Connection: %s\n", mac.ToString(), connID.ToString())
        fmt.Printf("  Speed: %s bps\n\n", speed.ToString())
    }
}