package audit

func (value AuditEvent) Clone() AuditEvent {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []AuditEvent) []AuditEvent {
	if values == nil {
		return nil
	}
	result := make([]AuditEvent, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []AuditEvent) map[string]AuditEvent {
	result := make(map[string]AuditEvent, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
