package preview

import "sort"

type Registry struct {
	previewers []Previewer
}

func NewRegistry(list ...Previewer) *Registry {
	cp := append([]Previewer(nil), list...)
	sort.SliceStable(cp, func(i, j int) bool {
		return cp[i].Priority() > cp[j].Priority()
	})
	return &Registry{previewers: cp}
}

func (r *Registry) Resolve(req Request) Previewer {
	for _, p := range r.previewers {
		if p.CanHandle(req) {
			return p
		}
	}
	return nil
}
