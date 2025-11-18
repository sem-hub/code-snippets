func executeWMIQuery(wmi *ole.IDispatch, query string) (*ole.IDispatch, error) {
    resultRaw, err := oleutil.CallMethod(wmi, "ExecQuery", query)
    if err != nil {
        return nil, err
    }
    return resultRaw.ToIDispatch(), nil
}

func getResultCount(result *ole.IDispatch) int {
    countVar, err := oleutil.GetProperty(result, "Count")
    if err != nil {
        return 0
    }
    return int(countVar.Val)
}

func getItemByIndex(result *ole.IDispatch, index int) *ole.IDispatch {
    itemRaw, err := oleutil.CallMethod(result, "ItemIndex", index)
    if err != nil {
        return nil
    }
    return itemRaw.ToIDispatch()
}