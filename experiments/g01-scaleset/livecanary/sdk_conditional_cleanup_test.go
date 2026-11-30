//go:build !g01_pair_fixture

package livecanary

import (
	"context"
	"testing"
	"time"
)

func TestPinnedSDKDoesNotAdvertiseConditionalCleanupWithoutFence(t *testing.T) {
	var api API = &SDKAPI{}
	if _, ok := api.(ConditionalScaleSetDeleter); ok {
		t.Fatal("pinned SDK advertised conditional cleanup without a version/ETag API")
	}
}

func TestSDKAPIDoesNotExposeUnconditionalScaleSetDelete(t *testing.T) {
	type idOnlyDeleter interface {
		DeleteScaleSet(context.Context, int) error
	}
	var api API = &SDKAPI{}
	if _, ok := api.(idOnlyDeleter); ok {
		t.Fatal("SDKAPI exposes the unfenced ID-only Scale Set delete")
	}
}

func TestProductionApprovalRejectsScaleSetRetention(t *testing.T) {
	a := approval()
	now := time.Now()
	if err := a.Validate(now); err != nil {
		t.Fatal(err)
	}
	a.RetainScaleSet = true
	if err := a.Validate(now); err != ErrApproval {
		t.Fatalf("production retention approval: %v", err)
	}
}
