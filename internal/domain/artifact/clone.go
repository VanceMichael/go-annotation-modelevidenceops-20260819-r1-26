package artifact

func (value ModelArtifact) Clone() ModelArtifact {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []ModelArtifact) []ModelArtifact {
	if values == nil {
		return nil
	}
	result := make([]ModelArtifact, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []ModelArtifact) map[string]ModelArtifact {
	result := make(map[string]ModelArtifact, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
