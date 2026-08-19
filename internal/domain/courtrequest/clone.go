package courtrequest

func (value CourtRequest) Clone() CourtRequest {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []CourtRequest) []CourtRequest {
	if values == nil {
		return nil
	}
	result := make([]CourtRequest, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []CourtRequest) map[string]CourtRequest {
	result := make(map[string]CourtRequest, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
