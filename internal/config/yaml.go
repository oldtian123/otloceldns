package config

import "gopkg.in/yaml.v3"

func yamlUnmarshal(data []byte, out any) error {
	return yaml.Unmarshal(data, out)
}

func (l *ListenAddresses) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var listen string
		if err := value.Decode(&listen); err != nil {
			return err
		}
		*l = ListenAddresses{listen}
		return nil
	case yaml.SequenceNode:
		var listen []string
		if err := value.Decode(&listen); err != nil {
			return err
		}
		*l = ListenAddresses(listen)
		return nil
	default:
		return yaml.Unmarshal([]byte(value.Value), l)
	}
}
