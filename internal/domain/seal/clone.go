package seal

func (value EvidenceSeal) Clone() EvidenceSeal {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []EvidenceSeal) []EvidenceSeal {
	if values == nil {
		return nil
	}
	result := make([]EvidenceSeal, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []EvidenceSeal) map[string]EvidenceSeal {
	result := make(map[string]EvidenceSeal, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
