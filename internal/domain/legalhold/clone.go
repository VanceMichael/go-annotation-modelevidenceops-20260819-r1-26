package legalhold

func (value LegalHold) Clone() LegalHold {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []LegalHold) []LegalHold {
	if values == nil {
		return nil
	}
	result := make([]LegalHold, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []LegalHold) map[string]LegalHold {
	result := make(map[string]LegalHold, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
