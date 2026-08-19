package examiner

func (value Examiner) Clone() Examiner {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []Examiner) []Examiner {
	if values == nil {
		return nil
	}
	result := make([]Examiner, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []Examiner) map[string]Examiner {
	result := make(map[string]Examiner, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
