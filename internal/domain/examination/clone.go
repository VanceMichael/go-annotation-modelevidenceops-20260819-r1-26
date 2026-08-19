package examination

func (value ExaminationJob) Clone() ExaminationJob {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []ExaminationJob) []ExaminationJob {
	if values == nil {
		return nil
	}
	result := make([]ExaminationJob, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []ExaminationJob) map[string]ExaminationJob {
	result := make(map[string]ExaminationJob, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
