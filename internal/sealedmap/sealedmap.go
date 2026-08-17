package sealedmap
import "errors"
var ErrSealed = errors.New("sealed")
type Map struct { m map[string]string; sealed bool }
func New() *Map { return &Map{m: make(map[string]string)} }
func (m *Map) Seal() { m.sealed = true }
func (m *Map) Put(k, v string) error {
	if m.sealed { return ErrSealed }
	m.m[k] = v
	return nil
}
