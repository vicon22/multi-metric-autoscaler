package predictors

import "autoscaler/api/v1"

type Predictor interface {
    Predict(now time.Time, spec PredictedSpec) (int32, error)
}

var registry = map[string]Predictor{}

func Register(name string, p Predictor) {
	registry[name] = p
}

func Get(name string) Predictor {
	return registry[name]
}