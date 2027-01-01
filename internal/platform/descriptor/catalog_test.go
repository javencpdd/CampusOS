package descriptor

import "testing"

type embedded string

func (s embedded) Descriptor() string { return string(s) }

func TestLoad(t *testing.T) {
	a := embedded("id: a\nname: Alpha")
	b := embedded("id: b\nname: Beta\nrequires: [a]")
	if c, err := Load(b, a); err != nil || len(c) != 2 {
		t.Errorf("valid catalog: %v", err)
	}
	for _, bad := range [][]Module{
		{a, a}, {b}, {b, a + "\nrequires: [b]"}, {a, b + "\nunknown: true"},
		{a + "\n---\nid: c"}, {embedded("id: a")}, {a, embedded("id: x\nname: X\nrequires: [a,a]")},
	} {
		if _, err := Load(bad...); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}
