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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CustomDomainTemplateSpec defines the desired state of CustomDomainTemplate
type CustomDomainTemplateSpec struct {

	// +kubebuilder:validation:Enum=nginx;traefik
	IngressClassName string `json:"ingressClassName"`

	// +optional
	ControllerSpecificConfig ControllerSpecificConfig `json:"controllerSpecificConfig"`
}

type ControllerSpecificConfig struct {

	// Nginx router
	// +optional
	Nginx *NginxConfig `json:"nginx,omitempty"`

	// Traefik router
	// +optional
	Traefik *TraefikIngressRouteConfig `json:"traefik,omitempty"`
}

type NginxConfig struct {
}

type TraefikIngressRouteConfig struct {
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// +optional
	EntryPoints []string `json:"entryPoints"`

	// +optional
	Routers []TraefikRouter `json:"routers"`
}

type TraefikRouter struct {
	Kind string `json:"kind"`

	// Use template for match
	// For example: {{ .Host }}
	Match string `json:"match"`

	// +optional
	Priority int `json:"priority"`

	// +optional
	Middlewares []TraefikMiddleware `json:"middlewares"`

	// +optional
	Services []TraefikService `json:"services"`
}

type TraefikMiddleware struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

type TraefikService struct {
	Name string `json:"name"`

	Port int `json:"port"`
}

// IngressTemplateStatus defines the observed state of IngressTemplate.
type CustomDomainTemplateStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true

// CustomDomainTemplate is the Schema for the customdomaintemplates API
type CustomDomainTemplate struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of IngressTemplate
	// +required
	Spec CustomDomainTemplateSpec `json:"spec"`

	// status defines the observed state of CustomDomainTemplate
	// +optional
	Status CustomDomainTemplateStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// CustomDomainTemplateList contains a list of CustomDomainTemplate
type CustomDomainTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CustomDomainTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CustomDomainTemplate{}, &CustomDomainTemplateList{})
}
