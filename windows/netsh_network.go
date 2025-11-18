// Предпочтительный способ - через netsh
func ConfigureNetworkSafe(interfaceName, ip, mask string) error {
    // 1. Проверяем существование интерфейса
    if !interfaceExists(interfaceName) {
        return fmt.Errorf("interface %s not found", interfaceName)
    }

    // 2. Настраиваем через netsh
    if err := setIPWithNetsh(interfaceName, ip, mask); err != nil {
        // 3. Fallback на WinAPI
        netIP := net.ParseIP(ip)
        if netIP == nil {
            return fmt.Errorf("invalid IP address: %s", ip)
        }
        
        netMask := net.IPMask(net.ParseIP(mask).To4())
        if netMask == nil {
            return fmt.Errorf("invalid subnet mask: %s", mask)
        }

        return setIPWithWinAPI(interfaceName, netIP, netMask)
    }

    return nil
}

func interfaceExists(name string) bool {
    cmd := exec.Command("netsh", "interface", "show", "interface", name)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return false
    }
    return strings.Contains(string(output), "Connected") || strings.Contains(string(output), "Disconnected")
}