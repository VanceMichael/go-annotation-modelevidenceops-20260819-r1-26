package review

func (value ReviewSignature) Clone() ReviewSignature {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []ReviewSignature) []ReviewSignature {
	if values == nil {
		return nil
	}
	result := make([]ReviewSignature, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []ReviewSignature) map[string]ReviewSignature {
	result := make(map[string]ReviewSignature, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
