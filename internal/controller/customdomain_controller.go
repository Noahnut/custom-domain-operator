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
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	networkingv1alpha1 "github.com/Noahnut/custom-domain-operator/api/v1alpha1"
)

// CustomDomainIngressRouterReconciler reconciles a CustomDomainIngressRouter object
type CustomDomainReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

const (
	IngressClassNameNginx   = "nginx"
	IngressClassNameTraefik = "traefik"
)

// +kubebuilder:rbac:groups=networking.customdomain.com,resources=customdomainingressrouters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.customdomain.com,resources=customdomainingressrouters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=networking.customdomain.com,resources=customdomainingressrouters/finalizers,verbs=update
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=cert-manager.io,resources=certificates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.customdomain.com,resources=ingresstemplates,verbs=get;list;watch
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
// ... existing code ...
func (r *CustomDomainReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var ingressRouter networkingv1alpha1.CustomDomain
	if err := r.Get(ctx, req.NamespacedName, &ingressRouter); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	var template networkingv1alpha1.CustomDomainTemplate
	if err := r.Get(ctx, types.NamespacedName{
		Name:      ingressRouter.Spec.TemplateName,
		Namespace: ingressRouter.Namespace,
	}, &template); err != nil {
		log.Error(err, "cannot find CustomDomainTemplate", "template", ingressRouter.Spec.TemplateName)
		return ctrl.Result{}, err
	}

	if err := r.reconcileIngressRouter(ctx, &ingressRouter, &template); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *CustomDomainReconciler) reconcileIngressRouter(
	ctx context.Context,
	ingressRouter *networkingv1alpha1.CustomDomain,
	template *networkingv1alpha1.CustomDomainTemplate,
) error {
	log := logf.FromContext(ctx)

	if ingressRouter.Spec.TLS.Enabled {
		if err := r.reconcileIngressRouterTLS(ctx, ingressRouter, template); err != nil {
			return err
		}
	}

	switch template.Spec.IngressClassName {
	case IngressClassNameNginx:
		return r.reconcileIngressRouterNginx(ctx, ingressRouter, template)
	case IngressClassNameTraefik:
		return r.reconcileIngressRouterTraefik(ctx, ingressRouter, template)
	default:
		log.Error(fmt.Errorf("invalid ingress class name: %s", template.Spec.IngressClassName), "invalid ingress class name")
		return fmt.Errorf("invalid ingress class name: %s", template.Spec.IngressClassName)
	}
}

func (r *CustomDomainReconciler) reconcileIngressRouterTLS(
	ctx context.Context,
	customdomain *networkingv1alpha1.CustomDomain,
	template *networkingv1alpha1.CustomDomainTemplate,
) error {
	log := logf.FromContext(ctx)

	ingresClass := ""

	switch template.Spec.IngressClassName {
	case IngressClassNameNginx:
		ingresClass = "nginx"
	case IngressClassNameTraefik:
		ingresClass = "traefik"
	default:
		log.Error(fmt.Errorf("invalid ingress class name: %s", template.Spec.IngressClassName), "invalid ingress class name")
		return fmt.Errorf("invalid ingress class name: %s", template.Spec.IngressClassName)
	}

	hosts := customdomain.Spec.TemplateData.Hosts

	log.Info("hosts", "hosts", hosts)

	for _, host := range hosts {

		issuer := &unstructured.Unstructured{}
		issuer.SetAPIVersion("cert-manager.io/v1")
		issuer.SetKind("ClusterIssuer")
		issuer.SetName(getIssuerName(host))

		secretsName := getTLSSecretName(host)

		hasTLSSecret, err := r.hasTLSSecret(ctx, customdomain.Namespace, host)
		log.Info("hasTLSSecret", "hasTLSSecret", hasTLSSecret)
		if err != nil {
			return err
		}

		if hasTLSSecret {
			continue
		}

		result, err := ctrl.CreateOrUpdate(ctx, r.Client, issuer, func() error {

			acme := map[string]interface{}{
				"email":  customdomain.Spec.TLS.Email,
				"server": customdomain.Spec.TLS.Server,
				"privateKeySecretRef": map[string]interface{}{
					"name": getIssuerName(host),
				},
				"solvers": []interface{}{
					map[string]interface{}{
						"http01": map[string]interface{}{
							"ingress": map[string]interface{}{
								"class": ingresClass,
							},
						},
					},
				},
			}

			if _, ok := customdomain.Spec.TLS.Options["skipTLSVerify"]; ok {
				if customdomain.Spec.TLS.Options["skipTLSVerify"] == "true" {
					acme["skipTLSVerify"] = true
				} else {
					acme["skipTLSVerify"] = false
				}
			}

			clusterIssuerSpec := map[string]interface{}{
				"acme": acme,
			}

			if err := unstructured.SetNestedMap(issuer.Object, clusterIssuerSpec, "spec"); err != nil {
				return err
			}

			return nil
		})
		if err != nil {
			log.Error(err, "failed to create or update issuer")
			return err
		}

		log.Info("issuer", "result", result)

		certificate := &unstructured.Unstructured{}
		certificate.SetAPIVersion("cert-manager.io/v1")
		certificate.SetKind("Certificate")
		certificate.SetName(getCertificateName(host))
		certificate.SetNamespace(customdomain.Namespace)

		result, err = ctrl.CreateOrUpdate(ctx, r.Client, certificate, func() error {
			spec := map[string]interface{}{
				"issuerRef": map[string]interface{}{
					"kind": "ClusterIssuer",
					"name": getIssuerName(host),
				},
				"dnsNames":   []interface{}{host},
				"secretName": secretsName,
			}

			if err := unstructured.SetNestedMap(certificate.Object, spec, "spec"); err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			log.Error(err, "failed to create or update certificate")
			return err
		}

		log.Info("certificate", "result", result)
	}

	return nil
}

func (r *CustomDomainReconciler) reconcileIngressRouterTraefik(
	ctx context.Context,
	customdomain *networkingv1alpha1.CustomDomain,
	template *networkingv1alpha1.CustomDomainTemplate,
) error {
	log := logf.FromContext(ctx)

	log.Info("hosts", "hosts", customdomain.Spec.TemplateData.Hosts)

	for _, host := range customdomain.Spec.TemplateData.Hosts {
		traefikIngressRouter := &unstructured.Unstructured{}

		ingrssRouterName := getIngressRouterName(host)

		traefikIngressRouter.SetGroupVersionKind(schema.GroupVersionKind{
			Group:   "traefik.io",
			Version: "v1alpha1",
			Kind:    "IngressRoute",
		})
		traefikIngressRouter.SetName(ingrssRouterName)
		traefikIngressRouter.SetNamespace(customdomain.Namespace)

		err := r.Get(ctx, types.NamespacedName{
			Name:      ingrssRouterName,
			Namespace: customdomain.Namespace,
		}, traefikIngressRouter)

		log.Info("traefikIngressRouter", "traefikIngressRouter", ingrssRouterName)

		if err != nil && !errors.IsNotFound(err) {
			return err
		}

		result, err := ctrl.CreateOrUpdate(ctx, r.Client, traefikIngressRouter, func() error {
			traefikBuilder := TraefikBuilder{
				ctx:                          ctx,
				traefikIngressRouterTemplate: template.Spec.ControllerSpecificConfig.Traefik,
				hostName:                     host,
				TLSEnabled:                   customdomain.Spec.TLS.Enabled,
			}

			spec, err := traefikBuilder.Build()
			if err != nil {
				return err
			}

			if err := unstructured.SetNestedMap(traefikIngressRouter.Object, spec, "spec"); err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			return err
		}

		log.Info("traefik ingress router", "result", result)
	}

	return nil
}

func (r *CustomDomainReconciler) reconcileIngressRouterNginx(
	ctx context.Context,
	customdomain *networkingv1alpha1.CustomDomain,
	template *networkingv1alpha1.CustomDomainTemplate,
) error {
	log := logf.FromContext(ctx)

	log.Info("hosts", "hosts", customdomain.Spec.TemplateData.Hosts)
	log.Info("template", "template", template)

	return nil
}

func (r *CustomDomainReconciler) hasTLSSecret(
	ctx context.Context,
	namespace string,
	hostName string,
) (bool, error) {

	var sec corev1.Secret

	err := r.Get(ctx, types.NamespacedName{
		Name:      getTLSSecretName(hostName),
		Namespace: namespace,
	}, &sec)

	if err != nil {
		if errors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	return string(sec.Data["tls.crt"]) != "" && string(sec.Data["tls.key"]) != "", nil
}

func toIfaceSlice(ss []string) []interface{} {
	out := make([]interface{}, 0, len(ss))
	for _, s := range ss {
		out = append(out, s)
	}
	return out
}

// SetupWithManager sets up the controller with the Manager.
func (r *CustomDomainReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&networkingv1alpha1.CustomDomain{}).
		Named("customdomain").
		Complete(r)
}
