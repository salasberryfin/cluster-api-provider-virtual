package vcluster

import (
	"context"
	"errors"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"

	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines"
)

const kubeconfig = `apiVersion: v1
kind: Config
clusters:
- name: demo
  cluster:
    server: https://demo.demo.svc:443
contexts:
- name: demo
  context:
    cluster: demo
    user: demo
current-context: demo
users:
- name: demo
  user:
    token: token
`

func TestStatus(t *testing.T) {
	tests := []struct {
		name       string
		secrets    []corev1.Secret
		wantReady  bool
		wantHost   string
		wantPort   int32
		wantNotRdy bool
	}{
		{
			name:       "kubeconfig not published yet",
			secrets:    nil,
			wantNotRdy: true,
		},
		{
			name: "kubeconfig secret is still empty",
			secrets: []corev1.Secret{
				secret("demo", map[string][]byte{kubeconfigKey: nil}),
			},
			wantNotRdy: true,
		},
		{
			name: "kubeconfig published",
			secrets: []corev1.Secret{
				secret("demo", map[string][]byte{kubeconfigKey: []byte(kubeconfig)}),
			},
			wantReady: true,
			wantHost:  "demo.demo.svc",
			wantPort:  443,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := fake.NewClientset()
			for i := range tt.secrets {
				if _, err := client.CoreV1().Secrets(tt.secrets[i].Namespace).Create(context.Background(), &tt.secrets[i], metav1.CreateOptions{}); err != nil {
					t.Fatalf("creating secret: %v", err)
				}
			}

			status, err := status(context.Background(), client, "demo")
			if tt.wantNotRdy {
				if !errors.Is(err, engines.ErrNotReady) {
					t.Fatalf("got error %v, want %v", err, engines.ErrNotReady)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if status.Ready != tt.wantReady {
				t.Errorf("got ready %v, want %v", status.Ready, tt.wantReady)
			}

			if status.Endpoint.Host != tt.wantHost || status.Endpoint.Port != tt.wantPort {
				t.Errorf("got endpoint %s:%d, want %s:%d", status.Endpoint.Host, status.Endpoint.Port, tt.wantHost, tt.wantPort)
			}

			if len(status.Kubeconfig) == 0 {
				t.Error("got empty kubeconfig")
			}
		})
	}
}

func TestAPIEndpoint(t *testing.T) {
	tests := []struct {
		name     string
		server   string
		wantHost string
		wantPort int32
	}{
		{
			name:     "explicit port",
			server:   "https://vc.example.com:8443",
			wantHost: "vc.example.com",
			wantPort: 8443,
		},
		{
			name:     "default https port",
			server:   "https://vc.example.com",
			wantHost: "vc.example.com",
			wantPort: 443,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoint, err := apiEndpoint([]byte(kubeconfigWithServer(tt.server)))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := clusterv1.APIEndpoint{Host: tt.wantHost, Port: tt.wantPort}
			if endpoint != want {
				t.Errorf("got %+v, want %+v", endpoint, want)
			}
		})
	}
}

func TestChartValues(t *testing.T) {
	values, err := chartValues("", "demo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	export, _ := values["exportKubeConfig"].(map[string]any)
	if server, _ := export["server"].(string); server != "https://demo.demo.svc:443" {
		t.Errorf("got server %q, want the vcluster service", server)
	}

	values, err = chartValues("exportKubeConfig:\n  server: https://my.domain\n", "demo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	export, _ = values["exportKubeConfig"].(map[string]any)
	if server, _ := export["server"].(string); server != "https://my.domain" {
		t.Errorf("got server %q, want the user's server", server)
	}
}

func secret(name string, data map[string][]byte) corev1.Secret {
	return corev1.Secret{
		Name: "vc-" + name, Namespace: name,
		Data: data,
	}
}

func kubeconfigWithServer(server string) string {
	return `apiVersion: v1
kind: Config
clusters:
- name: demo
  cluster:
    server: ` + server + `
contexts:
- name: demo
  context:
    cluster: demo
    user: demo
current-context: demo
users:
- name: demo
  user:
    token: token
`
}
