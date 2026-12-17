// SPDX-License-Identifier: MIT

package provider_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cloudbase/garm-provider-common/params"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/mercedes-benz/garm-provider-k8s/internal/provider"
	"github.com/mercedes-benz/garm-provider-k8s/internal/spec"
	"github.com/mercedes-benz/garm-provider-k8s/pkg/config"
)

func bearerTestParams() params.BootstrapInstance {
	return params.BootstrapInstance{
		Name:          instanceName,
		PoolID:        poolID,
		Image:         "runner:linux-ubuntu-22.04-x86_64",
		RepoURL:       "https://github.com/org/repo",
		InstanceToken: "secret-token",
		OSArch:        "amd64",
		OSType:        "linux",
	}
}

func TestDeleteInstanceRemovesTheBearerTokenSecret(t *testing.T) {
	config.Config = config.ProviderConfig{RunnerNamespace: "runner"}
	client := fake.NewSimpleClientset()
	p, err := provider.NewKubernetesProvider(client, controllerID, poolID)
	require.NoError(t, err)

	_, err = p.CreateInstance(context.Background(), bearerTestParams())
	require.NoError(t, err)
	require.NoError(t, p.DeleteInstance(context.Background(), instanceName))

	_, err = client.CoreV1().Secrets("runner").Get(context.Background(), spec.BearerTokenSecretName(instanceName), metav1.GetOptions{})
	assert.True(t, apierrors.IsNotFound(err), "secret should be gone, got %v", err)
}

func TestAFailedPodCreateLeavesNoBearerTokenSecret(t *testing.T) {
	config.Config = config.ProviderConfig{RunnerNamespace: "runner"}
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("quota exceeded")
	})
	p, err := provider.NewKubernetesProvider(client, controllerID, poolID)
	require.NoError(t, err)

	_, err = p.CreateInstance(context.Background(), bearerTestParams())
	require.Error(t, err)

	_, err = client.CoreV1().Secrets("runner").Get(context.Background(), spec.BearerTokenSecretName(instanceName), metav1.GetOptions{})
	assert.True(t, apierrors.IsNotFound(err), "secret should be gone, got %v", err)
}
