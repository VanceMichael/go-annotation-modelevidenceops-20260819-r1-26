package artifactversion

func (value ArtifactVersion) Clone() ArtifactVersion {
	result := value
	if value.Labels != nil {
		result.Labels = make(map[string]string, len(value.Labels))
		for key, item := range value.Labels {
			result.Labels[key] = item
		}
	}
	return result
}

func CloneAll(values []ArtifactVersion) []ArtifactVersion {
	if values == nil {
		return nil
	}
	result := make([]ArtifactVersion, len(values))
	for index, value := range values {
		result[index] = value.Clone()
	}
	return result
}

func IndexByID(values []ArtifactVersion) map[string]ArtifactVersion {
	result := make(map[string]ArtifactVersion, len(values))
	for _, value := range values {
		result[value.ID] = value.Clone()
	}
	return result
}
