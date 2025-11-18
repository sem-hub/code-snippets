func monitorProcesses() {
    wmi := connectToWMI()
    defer wmi.Release()

    query := "SELECT Name, ProcessId, WorkingSetSize, CommandLine FROM Win32_Process"
    processes, _ := executeWMIQuery(wmi, query)
    defer processes.Release()

    count := getResultCount(processes)
    for i := 0; i < count; i++ {
        process := getItemByIndex(processes, i)
        defer process.Release()

        name, _ := oleutil.GetProperty(process, "Name")
        pid, _ := oleutil.GetProperty(process, "ProcessId")
        memory, _ := oleutil.GetProperty(process, "WorkingSetSize")

        fmt.Printf("Process: %s (PID: %d, Memory: %s)\n", 
            name.ToString(), int(pid.Val), memory.ToString())
    }
}