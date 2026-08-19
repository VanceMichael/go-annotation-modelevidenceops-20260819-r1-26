package outbox

func (value OutboxJob) Clone() OutboxJob {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []OutboxJob) []OutboxJob {
	if values == nil {
		return nil
	}
	result := make([]OutboxJob, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []OutboxJob) map[string]OutboxJob {
	result := make(map[string]OutboxJob, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
