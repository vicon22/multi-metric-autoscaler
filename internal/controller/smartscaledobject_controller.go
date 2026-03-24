/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"time"

	autoscalingv1 "github.com/vicon22/multi-metric-autoscaler/api/v1"
	"github.com/vicon22/multi-metric-autoscaler/internal/collectors"
	"github.com/vicon22/multi-metric-autoscaler/internal/services"
)

// SmartScaledObjectReconciler reconciles a SmartScaledObject object
type SmartScaledObjectReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=autoscaling.diploma.local,resources=smartscaledobjects,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=autoscaling.diploma.local,resources=smartscaledobjects/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=autoscaling.diploma.local,resources=smartscaledobjects/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the SmartScaledObject object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.1/pkg/reconcile
func (r *SmartScaledObjectReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var smartScaledObject autoscalingv1.SmartScaledObject

	if err := r.Get(ctx, req.NamespacedName, &smartScaledObject); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	var deployment appsv1.Deployment
	err := r.Get(ctx, types.NamespacedName{
		Name:      smartScaledObject.Spec.ScaleTarget.Name,
		Namespace: req.Namespace,
	}, &deployment)

	if err != nil {
		return ctrl.Result{}, err
	}

	metrics := map[string]float64{}

	for _, trigger := range smartScaledObject.Spec.Triggers {

		switch trigger.Type {

		case "prometheus":
			query := trigger.Metadata["query"]
			server := trigger.Metadata["serverAddress"]
			name := trigger.Metadata["metricName"]

			value, err := collectors.QueryPrometheus(server, query)
			if err != nil {
				return ctrl.Result{}, err
			}

			metrics[name] = value

		case "rabbitmq":
			queue := trigger.Metadata["queueName"]
			host := trigger.Metadata["host"]
			name := trigger.Metadata["metricName"]

			value, err := collectors.GetRabbitMQQueueLength(host, queue)
			if err != nil {
				return ctrl.Result{}, err
			}

			metrics[name] = value
		}
	}

	result, err := services.EvaluateFormula(smartScaledObject.Spec.Formula, metrics)
	if err != nil {
		return ctrl.Result{}, err
	}

	replicas := int32(result)

	if replicas < smartScaledObject.Spec.MinReplicas {
		replicas = smartScaledObject.Spec.MinReplicas
	}
	if replicas > smartScaledObject.Spec.MaxReplicas {
		replicas = smartScaledObject.Spec.MaxReplicas
	}

	deployment.Spec.Replicas = &replicas
	if err := r.Update(ctx, &deployment); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: time.Second * 15}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *SmartScaledObjectReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&autoscalingv1.SmartScaledObject{}).
		Named("smartscaledobject").
		Complete(r)
}
