/*
Copyright 2025.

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

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	networkingv1alpha1 "github.com/Noahnut/custom-domain-operator/api/v1alpha1"
)

// IngressTemplateReconciler reconciles a IngressTemplate object
type CustomDomainTemplateReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=networking.customdomain.com,resources=ingresstemplates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.customdomain.com,resources=ingresstemplates/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=networking.customdomain.com,resources=ingresstemplates/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the IngressTemplate object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *CustomDomainTemplateReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// TODO:add the logic to detect any changes in the CustomDomainTemplate object
	var customdomaintemplate networkingv1alpha1.CustomDomainTemplate
	if err := r.Get(ctx, req.NamespacedName, &customdomaintemplate); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	var customdomainList networkingv1alpha1.CustomDomainList
	if err := r.List(ctx, &customdomainList); err != nil {
		return ctrl.Result{}, err
	}

	for _, customdomain := range customdomainList.Items {
		if customdomain.Spec.TemplateName == customdomaintemplate.Name {

			traefikIngressRouter := &unstructured.Unstructured{}

			traefikIngressRouter.SetGroupVersionKind(schema.GroupVersionKind{
				Group:   "traefik.io",
				Version: "v1alpha1",
				Kind:    "IngressRoute",
			})
			traefikIngressRouter.SetName(customdomain.Name)
			traefikIngressRouter.SetNamespace(customdomain.Namespace)

			result, err := ctrl.CreateOrUpdate(ctx, r.Client, traefikIngressRouter, func() error {
				builder := TraefikBuilder{
					ctx:                          ctx,
					traefikIngressRouterTemplate: customdomaintemplate.Spec.ControllerSpecificConfig.Traefik,
					hostName:                     customdomain.Name,
					TLSEnabled:                   customdomain.Spec.TLS.Enabled,
				}
				spec, err := builder.Build()
				if err != nil {
					return err
				}
				if err := unstructured.SetNestedMap(traefikIngressRouter.Object, spec, "spec"); err != nil {
					return err
				}
				return nil
			})

			if err != nil {
				return ctrl.Result{}, err
			}

			log.Info("traefik ingress router", "result", result)

		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *CustomDomainTemplateReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&networkingv1alpha1.CustomDomainTemplate{}).
		Named("customdomaintemplate").
		Complete(r)
}
