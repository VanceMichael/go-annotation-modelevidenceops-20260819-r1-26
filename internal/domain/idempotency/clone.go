package idempotency

func (value IdempotencyKey) Clone() IdempotencyKey {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []IdempotencyKey) []IdempotencyKey {
	if values == nil {
		return nil
	}
	result := make([]IdempotencyKey, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []IdempotencyKey) map[string]IdempotencyKey {
	result := make(map[string]IdempotencyKey, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
