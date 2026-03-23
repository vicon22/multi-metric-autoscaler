package services

import (
	"github.com/Knetic/govaluate"
)

func EvaluateFormula(formula string, metrics map[string]float64) (float64, error) {
	expression, err := govaluate.NewEvaluableExpression(formula)
	if err != nil {
		return 0, err
	}

	parameters := make(map[string]interface{})
	for k, v := range metrics {
		parameters[k] = v
	}

	result, err := expression.Evaluate(parameters)
	if err != nil {
		return 0, err
	}

	return result.(float64), nil
}
