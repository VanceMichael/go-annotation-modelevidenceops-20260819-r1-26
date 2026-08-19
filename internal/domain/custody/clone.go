package custody

func (value CustodyTransfer) Clone() CustodyTransfer {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []CustodyTransfer) []CustodyTransfer {
	if values == nil {
		return nil
	}
	result := make([]CustodyTransfer, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []CustodyTransfer) map[string]CustodyTransfer {
	result := make(map[string]CustodyTransfer, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
