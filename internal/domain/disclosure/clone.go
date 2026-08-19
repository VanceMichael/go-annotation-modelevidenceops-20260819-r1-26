package disclosure

func (value DisclosurePackage) Clone() DisclosurePackage {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []DisclosurePackage) []DisclosurePackage {
	if values == nil {
		return nil
	}
	result := make([]DisclosurePackage, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []DisclosurePackage) map[string]DisclosurePackage {
	result := make(map[string]DisclosurePackage, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
