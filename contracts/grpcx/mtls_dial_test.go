package grpcx

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func clearTLSEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"GRPC_TLS_CA_FILE", "GRPC_TLS_CERT_FILE", "GRPC_TLS_KEY_FILE", "GRPC_MTLS_REQUIRED"} {
		t.Setenv(key, "")
	}
}

func TestServerOptionsWithoutTLS(t *testing.T) {
	clearTLSEnv(t)
	options, err := ServerOptionsFromEnv()
	if err != nil {
		t.Fatalf("ServerOptionsFromEnv: %v", err)
	}
	if len(options) != 2 {
		t.Fatalf("options = %d, want the locale interceptors only", len(options))
	}
}

func TestServerOptionsRequiresCompleteConfiguration(t *testing.T) {
	clearTLSEnv(t)
	t.Setenv("GRPC_MTLS_REQUIRED", "true")
	if _, err := ServerOptionsFromEnv(); err == nil {
		t.Fatal("missing certificates must fail when mTLS is required")
	}

	clearTLSEnv(t)
	t.Setenv("GRPC_TLS_CA_FILE", "ca.pem")
	if _, err := ServerOptionsFromEnv(); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("partial configuration must fail, got %v", err)
	}
}

func TestServerOptionsInvalidFiles(t *testing.T) {
	clearTLSEnv(t)
	dir := t.TempDir()
	t.Setenv("GRPC_TLS_CA_FILE", filepath.Join(dir, "missing-ca.pem"))
	t.Setenv("GRPC_TLS_CERT_FILE", filepath.Join(dir, "missing-cert.pem"))
	t.Setenv("GRPC_TLS_KEY_FILE", filepath.Join(dir, "missing-key.pem"))
	if _, err := ServerOptionsFromEnv(); err == nil {
		t.Fatal("missing files must fail")
	}
}

func TestClientTransportCredentialsRequiresFiles(t *testing.T) {
	dir := t.TempDir()
	if _, err := ClientTransportCredentials(MTLSFiles{
		CAFile:   filepath.Join(dir, "missing-ca.pem"),
		CertFile: filepath.Join(dir, "missing-cert.pem"),
		KeyFile:  filepath.Join(dir, "missing-key.pem"),
	}); err == nil {
		t.Fatal("missing CA must fail")
	}

	ca := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(ca, []byte("not-a-cert"), 0o600); err != nil {
		t.Fatalf("write ca: %v", err)
	}
	if _, err := ClientTransportCredentials(MTLSFiles{CAFile: ca}); err == nil || !strings.Contains(err.Error(), "invalid CA") {
		t.Fatalf("invalid CA = %v", err)
	}
}

func TestClientTransportCredentialsAcceptsValidFiles(t *testing.T) {
	caFile, certFile, keyFile := writeTestMTLSFiles(t)
	creds, err := ClientTransportCredentials(MTLSFiles{
		CAFile:   caFile,
		CertFile: certFile,
		KeyFile:  keyFile,
	})
	if err != nil {
		t.Fatalf("ClientTransportCredentials: %v", err)
	}
	if creds == nil {
		t.Fatal("ClientTransportCredentials returned nil credentials")
	}
	if got := creds.Info().SecurityProtocol; got != "tls" {
		t.Fatalf("SecurityProtocol = %q, want tls", got)
	}
}

func writeTestMTLSFiles(t *testing.T) (caFile, certFile, keyFile string) {
	t.Helper()
	dir := t.TempDir()
	now := time.Now()

	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "grpcx-test-ca"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create CA certificate: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA certificate: %v", err)
	}

	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	clientTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "grpcx-test-client"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTemplate, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create client certificate: %v", err)
	}
	clientKeyDER, err := x509.MarshalECPrivateKey(clientKey)
	if err != nil {
		t.Fatalf("marshal client key: %v", err)
	}

	caFile = filepath.Join(dir, "ca.pem")
	certFile = filepath.Join(dir, "client.pem")
	keyFile = filepath.Join(dir, "client-key.pem")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0o644); err != nil {
		t.Fatalf("write CA: %v", err)
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: clientDER}), 0o644); err != nil {
		t.Fatalf("write client cert: %v", err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: clientKeyDER}), 0o600); err != nil {
		t.Fatalf("write client key: %v", err)
	}
	return caFile, certFile, keyFile
}

func TestServerOptionRequiresCA(t *testing.T) {
	dir := t.TempDir()
	if _, err := ServerOption(MTLSFiles{CAFile: filepath.Join(dir, "missing.pem")}); err == nil {
		t.Fatal("missing CA must fail")
	}
}

func TestDialService(t *testing.T) {
	if _, err := DialService("", MTLSFiles{}); err == nil {
		t.Fatal("empty URL must fail")
	}
	if _, err := DialService("https://identity:9090", MTLSFiles{
		CAFile:   filepath.Join(t.TempDir(), "missing.pem"),
		CertFile: filepath.Join(t.TempDir(), "missing.pem"),
		KeyFile:  filepath.Join(t.TempDir(), "missing.pem"),
	}); err == nil {
		t.Fatal("missing credentials must fail")
	}
}
