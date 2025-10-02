package controller

import "strings"

func getTLSSecretName(hostName string) string {
	return strings.ReplaceAll(hostName, ".", "-") + "-secret"
}

func getIssuerName(hostName string) string {
	return strings.ReplaceAll(hostName, ".", "-") + "-issuer"
}

func getCertificateName(hostName string) string {
	return strings.ReplaceAll(hostName, ".", "-") + "-certificate"
}

func getIngressRouterName(hostName string) string {
	return strings.ReplaceAll(hostName, ".", "-") + "-ingress-router"
}
