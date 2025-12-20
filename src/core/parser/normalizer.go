package parser

type Normalizer struct{}

func NewNormalizer() *Normalizer {
	return &Normalizer{}
}

func (n *Normalizer) NormalizeEnv(data []byte) ([]byte, error) {
	return data, nil
}

func (n *Normalizer) NormalizeYAML(data []byte) ([]byte, error) {
	return data, nil
}

func (n *Normalizer) NormalizeJSON(data []byte) ([]byte, error) {
	return data, nil
}
