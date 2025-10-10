package yamlembed

import (
	"strings"

	"gopkg.in/yaml.v3"
)

type Foo struct {
	A string `yaml:"aa"`
	p int64
}

type FlowSeq []any

func (s FlowSeq) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
	for _, v := range s {
		var c yaml.Node
		if err := c.Encode(v); err != nil {
			return nil, err
		}

		n.Content = append(n.Content, &c)
	}

	return n, nil
}

func (s *FlowSeq) UnmarshalYAML(n *yaml.Node) error {
	var tmp []any
	if err := n.Decode(&tmp); err != nil {
		return err
	}

	*s = FlowSeq(tmp)

	return nil
}

type Bar struct {
	I      int64    `yaml:"-"`
	B      string   `yaml:"b"`
	UpperB string   `yaml:"-"`
	OI     []string `yaml:"oi,omitempty"`
	F      FlowSeq  `yaml:"f,omitempty"`
}

func (b *Bar) UnmarshalYAML(node *yaml.Node) error {
	var raw struct {
		B  string   `yaml:"b"`
		OI []string `yaml:"oi"`
		F  FlowSeq  `yaml:"f"`
	}
	if err := node.Decode(&raw); err != nil {
		return err
	}

	b.B = raw.B
	b.UpperB = strings.ToUpper(raw.B)
	b.OI = raw.OI
	b.F = raw.F

	return nil
}

type Baz struct {
	Foo `yaml:",inline"`
	Bar `yaml:",inline"`
}

func (b *Baz) UnmarshalYAML(n *yaml.Node) error {
	var foo Foo
	if err := n.Decode(&foo); err != nil {
		return err
	}

	var bar Bar
	if err := n.Decode(&bar); err != nil {
		return err
	}

	b.Foo = foo
	b.Bar = bar

	return nil
}

func (b Baz) MarshalYAML() (any, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	if b.A != "" {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "aa"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: b.A},
		)
	}

	if b.B != "" {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "b"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: b.B},
		)
	}

	if len(b.F) > 0 {
		val, err := b.F.MarshalYAML()
		if err != nil {
			return nil, err
		}

		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "f"},
			val.(*yaml.Node),
		)
	}

	return m, nil
}
