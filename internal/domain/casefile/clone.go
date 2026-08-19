package casefile

func (value CaseFile) Clone() CaseFile {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []CaseFile) []CaseFile {
	if values == nil {
		return nil
	}
	result := make([]CaseFile, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []CaseFile) map[string]CaseFile {
	result := make(map[string]CaseFile, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
