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

// CustomDomainSpec defines the desired state of CustomDomain
type CustomDomainSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// foo is an example field of CustomDomain. Edit customdomain_types.go to remove/update
	TemplateName string       `json:"templateName"`
	TemplateData TemplateData `json:"templateData,omitempty"`

	// +optional
	TLS TLS `json:"tls,omitempty"`
}

type TemplateData struct {
	Hosts []string `json:"hosts,omitempty"`
}

type TLS struct {
	// +optional
	Enabled bool `json:"enabled"`

	// +optional
	Email string `json:"email"`

	// +optional
	Server string `json:"server"`

	// +optional
	Options map[string]string `json:"options,omitempty"`
}

// IngressRouterStatus defines the observed state of IngressRouter.
type CustomDomainStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	Ready bool `json:"ready"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=networking,shortName=ir,scope=Namespaced
type CustomDomain struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of IngressRouter
	// +required
	Spec CustomDomainSpec `json:"spec"`

	// status defines the observed state of IngressRouter
	// +optional
	Status CustomDomainStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// CustomDomainList contains a list of CustomDomain
type CustomDomainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CustomDomain `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CustomDomain{}, &CustomDomainList{})
}
