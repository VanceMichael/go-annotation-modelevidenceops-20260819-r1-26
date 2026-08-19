package finding

func (value Finding) Clone() Finding {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []Finding) []Finding {
	if values == nil {
		return nil
	}
	result := make([]Finding, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []Finding) map[string]Finding {
	result := make(map[string]Finding, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
