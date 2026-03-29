package predictors

import (
    "fmt"
    "strconv"
    "strings"
    "time"
)

type SchedulePredictor struct{}

func init() {
    Register("schedule", &SchedulePredictor{})
}

func (p *SchedulePredictor) Predict(now time.Time, spec PredictedSpec) (int32, error) {
    hour := now.Hour()

    for _, entry := range spec.Schedule {
        parts := strings.Split(entry.Hours, "-")
        if len(parts) != 2 {
            return 0, fmt.Errorf("invalid hours format: %s", entry.Hours)
        }

        start, _ := strconv.Atoi(parts[0])
        end, _ := strconv.Atoi(parts[1])

        // интервал "19-0" → ночной переход через сутки
        if start < end {
            if hour >= start && hour < end {
                return entry.Replicas, nil
            }
        } else {
            // переход через полночь: 19-0
            if hour >= start || hour < end {
                return entry.Replicas, nil
            }
        }
    }

    return 0, fmt.Errorf("no schedule matched for hour %d", hour)
}