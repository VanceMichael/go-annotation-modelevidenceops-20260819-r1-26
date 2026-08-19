package retention

func (value RetentionPolicy) Clone() RetentionPolicy {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []RetentionPolicy) []RetentionPolicy {
	if values == nil {
		return nil
	}
	result := make([]RetentionPolicy, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []RetentionPolicy) map[string]RetentionPolicy {
	result := make(map[string]RetentionPolicy, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
