package controller

import (
	"bytes"
	"context"
	"fmt"
	text_template "text/template"

	networkingv1alpha1 "github.com/Noahnut/custom-domain-operator/api/v1alpha1"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

type TraefikBuilder struct {
	ctx                          context.Context
	traefikIngressRouterTemplate *networkingv1alpha1.TraefikIngressRouteConfig
	hostName                     string
	TLSEnabled                   bool
}

func (t *TraefikBuilder) Build() (map[string]interface{}, error) {
	spec := make(map[string]interface{})
	log := logf.FromContext(t.ctx)

	traefikTemplate := t.traefikIngressRouterTemplate

	if traefikTemplate == nil {
		log.Error(fmt.Errorf("traefik template is nil"), "traefik template is nil")
		return nil, fmt.Errorf("traefik template is nil")
	}

	if len(traefikTemplate.EntryPoints) > 0 {
		spec["entryPoints"] = toIfaceSlice(traefikTemplate.EntryPoints)
	}

	if len(traefikTemplate.Routers) > 0 {
		routers := make([]interface{}, 0)
		for _, router := range traefikTemplate.Routers {
			router_map := make(map[string]interface{})
			router_map["kind"] = router.Kind

			tmpl, err := text_template.New("").Parse(router.Match)
			if err != nil {
				log.Error(err, "failed to parse match template", "match", router.Match)
				return nil, err
			}

			var result bytes.Buffer
			if err := tmpl.Execute(&result, map[string]interface{}{
				"host": t.hostName,
			}); err != nil {
				log.Error(err, "failed to execute match template", "match", router.Match)
				return nil, err
			}
			router_map["match"] = result.String()

			if router.Priority != 0 {
				router_map["priority"] = int64(router.Priority)
			}

			if len(router.Middlewares) > 0 {
				mids := make([]interface{}, 0)
				for _, middleware := range router.Middlewares {
					mids = append(mids, map[string]interface{}{
						"name":      middleware.Name,
						"namespace": middleware.Namespace,
					})
				}
				router_map["middlewares"] = mids
			}

			if len(router.Services) > 0 {
				svcs := make([]interface{}, 0)

				for _, service := range router.Services {
					svcs = append(svcs, map[string]interface{}{
						"name": service.Name,
						"port": int64(service.Port),
					})
				}
				router_map["services"] = svcs
			}

			routers = append(routers, router_map)
		}

		spec["routes"] = routers
	}

	if t.TLSEnabled {
		spec["tls"] = map[string]interface{}{
			"secretName": getTLSSecretName(t.hostName),
		}
	}

	return spec, nil
}
