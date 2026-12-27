package cop

import (
	"errors"
	"fmt"
	"sort"
)

// Registry holds a deterministic collection of registered Cops without global mutable state.
type Registry struct {
	cops        map[string]Cop
	departments map[string]bool
}

// NewRegistry creates a new Registry populated with the provided cops.
func NewRegistry(cops ...Cop) (*Registry, error) {
	reg := &Registry{
		cops:        make(map[string]Cop, len(cops)),
		departments: make(map[string]bool),
	}
	for _, c := range cops {
		if err := reg.Register(c); err != nil {
			return nil, err
		}
	}
	return reg, nil
}

// Register adds a Cop to the registry, rejecting nil or duplicate cop names.
func (r *Registry) Register(c Cop) error {
	if c == nil {
		return errors.New("cannot register nil cop")
	}
	name := c.Name()
	if name == "" {
		return errors.New("cannot register cop with empty name")
	}
	if _, exists := r.cops[name]; exists {
		return fmt.Errorf("duplicate cop name %q", name)
	}
	r.cops[name] = c
	r.departments[c.Department()] = true
	return nil
}

// Get retrieves a registered Cop by its full name (e.g. "Style/AnyInterface").
func (r *Registry) Get(name string) (Cop, bool) {
	c, ok := r.cops[name]
	return c, ok
}

// HasDepartment reports whether at least one registered Cop belongs to dept.
func (r *Registry) HasDepartment(dept string) bool {
	return r.departments[dept]
}

// Departments returns all registered department names in deterministic sorted order.
func (r *Registry) Departments() []string {
	depts := make([]string, 0, len(r.departments))
	for dept := range r.departments {
		depts = append(depts, dept)
	}
	sort.Strings(depts)
	return depts
}

// All returns all registered Cops sorted by Name.
func (r *Registry) All() []Cop {
	all := make([]Cop, 0, len(r.cops))
	for _, c := range r.cops {
		all = append(all, c)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].Name() < all[j].Name()
	})
	return all
}

// ByDepartment returns all registered Cops belonging to dept, sorted by Name.
func (r *Registry) ByDepartment(dept string) []Cop {
	var matched []Cop
	for _, c := range r.cops {
		if c.Department() == dept {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Name() < matched[j].Name()
	})
	return matched
}

// IsAutocorrectable reports whether c advertises autocorrect support.
func IsAutocorrectable(c Cop) bool {
	ac, ok := c.(Autocorrector)
	return ok && ac.Autocorrectable()
}
