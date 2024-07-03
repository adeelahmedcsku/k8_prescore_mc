package transformers

import models "custom/prescore/plugin/models"

// Transformer interface
type Transformer interface {
	Transform(input models.RequestPayload) models.RequestPayload
}

// DefaultTransformer struct
type DefaultTransformer struct{}

func (t *DefaultTransformer) Transform(input models.RequestPayload) models.RequestPayload {
	// Implement your transformation logic here
	// This is just an example, modify it as per your needs
	return input
}

// AnotherTransformer struct (example of another transformer)
type AnotherTransformer struct{}

func (t *AnotherTransformer) Transform(input models.RequestPayload) models.RequestPayload {
	// Implement another transformation logic here
	return input
}

// TransformerFactory to create transformers
type TransformerFactory struct{}

func (f *TransformerFactory) GetTransformer(transformerType string) Transformer {
	switch transformerType {
	case "default":
		return &DefaultTransformer{}
	case "another":
		return &AnotherTransformer{}
	default:
		return &DefaultTransformer{}
	}
}
