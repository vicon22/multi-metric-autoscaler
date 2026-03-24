package collectors

type Collector interface {
	Collect(metadata map[string]string) (float64, error)
}

var registry = map[string]Collector{}

func Register(name string, collector Collector) {
	registry[name] = collector
}

func Get(name string) Collector {
	return registry[name]
}
