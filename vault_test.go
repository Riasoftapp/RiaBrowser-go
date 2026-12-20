//go:build windows

package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVaultHybridPortableAndLocalDPAPI(t *testing.T) {
	tmp := t.TempDir()
	vaultPath := filepath.Join(tmp, "RiaBrowser.vault")

	// 1. Set Master Password with rememberLocal=true and save two distinct localhost credentials with same email.
	vm := NewVaultManager(vaultPath)
	if vm.Status() != "uninitialized" {
		t.Fatalf("expected uninitialized, got %q", vm.Status())
	}
	if err := vm.SetMasterPassword("AnaParola#2026", true); err != nil {
		t.Fatalf("SetMasterPassword failed: %v", err)
	}
	if err := vm.Upsert("http://localhost/site1/admin/login.php?next=home", "user@example.com", "1234"); err != nil {
		t.Fatalf("Upsert site1 failed: %v", err)
	}
	if err := vm.Upsert("http://localhost/site2/admin/login.php", "user@example.com", "super-secret-99"); err != nil {
		t.Fatalf("Upsert site2 failed: %v", err)
	}

	// Verify file on disk is v2 JSON and contains ZERO plaintext credentials.
	raw, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("ReadFile vault failed: %v", err)
	}
	if strings.Contains(string(raw), "super-secret-99") || strings.Contains(string(raw), "user@example.com") || strings.Contains(string(raw), "AnaParola") {
		t.Fatalf("vault file must not contain plaintext credentials or master password")
	}

	// 2. Reopen on SAME PC -> must auto-unlock silently via local DPAPI key wrap.
	vmSamePC := NewVaultManager(vaultPath)
	if vmSamePC.Status() != "unlocked" || vmSamePC.IsLocked() {
		t.Fatalf("expected silent local unlock on same PC, got status=%q", vmSamePC.Status())
	}
	m1 := vmSamePC.FindBySiteKey("http://localhost/site1/admin/login.php")
	m2 := vmSamePC.FindBySiteKey("http://localhost/site2/admin/login.php")
	if len(m1) != 1 || m1[0].Password != "1234" {
		t.Fatalf("site1 lookup mismatch: %+v", m1)
	}
	if len(m2) != 1 || m2[0].Password != "super-secret-99" {
		t.Fatalf("site2 lookup mismatch: %+v", m2)
	}

	// 3. Simulate moving RiaBrowser.vault to ANOTHER Windows PC (DPAPI blob cannot decrypt on another machine).
	var env vaultFileV2
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal v2 failed: %v", err)
	}
	env.DPAPIKey = base64.StdEncoding.EncodeToString([]byte("foreign-pc-dpapi-blob-cannot-decrypt"))
	movedBytes, _ := json.MarshalIndent(env, "", "  ")
	if err := os.WriteFile(vaultPath, movedBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	vmOtherPC := NewVaultManager(vaultPath)
	if vmOtherPC.Status() != "locked" || !vmOtherPC.IsLocked() {
		t.Fatalf("expected locked state on foreign PC, got %q", vmOtherPC.Status())
	}
	if err := vmOtherPC.Unlock("wrong-password", true); !errors.Is(err, ErrWrongMasterPassword) {
		t.Fatalf("expected ErrWrongMasterPassword, got %v", err)
	}
	if err := vmOtherPC.Unlock("AnaParola#2026", true); err != nil {
		t.Fatalf("Unlock on foreign PC with valid master password failed: %v", err)
	}
	if vmOtherPC.Status() != "unlocked" {
		t.Fatalf("expected unlocked after valid master password")
	}
	m2After := vmOtherPC.FindBySiteKey("http://localhost/site2/admin/login.php")
	if len(m2After) != 1 || m2After[0].Password != "super-secret-99" {
		t.Fatalf("foreign PC decrypted credentials mismatch: %+v", m2After)
	}

	// After unlocking with rememberLocal=true, the new PC should now auto-unlock silently too!
	vmOtherPCNext := NewVaultManager(vaultPath)
	if vmOtherPCNext.Status() != "unlocked" {
		t.Fatalf("expected silent unlock on second launch after rememberLocal=true, got %q", vmOtherPCNext.Status())
	}

	// Changing Master Password MUST reject wrong current password and accept correct current password.
	if err := vmOtherPCNext.ChangeMasterPassword("wrong-current", "YeniParola#2027", true); !errors.Is(err, ErrWrongMasterPassword) {
		t.Fatalf("expected ErrWrongMasterPassword on wrong current password, got %v", err)
	}
	if err := vmOtherPCNext.ChangeMasterPassword("AnaParola#2026", "YeniParola#2027", true); err != nil {
		t.Fatalf("ChangeMasterPassword with valid current password failed: %v", err)
	}
	vmOtherPCNext.Lock()
	if err := vmOtherPCNext.Unlock("AnaParola#2026", true); !errors.Is(err, ErrWrongMasterPassword) {
		t.Fatalf("old master password should no longer unlock after change, got %v", err)
	}
	if err := vmOtherPCNext.Unlock("YeniParola#2027", true); err != nil {
		t.Fatalf("new master password should unlock after change: %v", err)
	}

	// Test /dir/ <-> /dir/index.php canonical matching and multi-user storage on same URL.
	if err := vmOtherPCNext.Upsert("http://localhost/web/demo-site/admin/index.php", "admin@example.local", "demo-pass-1"); err != nil {
		t.Fatal(err)
	}
	if got := vmOtherPCNext.FindBySiteKey("http://localhost/web/demo-site/admin/"); len(got) != 1 || got[0].Username != "admin@example.local" {
		t.Fatalf("expected /admin/ to match /admin/index.php, got %+v", got)
	}
	for _, u := range [][2]string{{"admin", "1234"}, {"editor", "1234"}, {"writer", "1234"}} {
		if err := vmOtherPCNext.Upsert("http://localhost/web/demo-cms/logon.php", u[0], u[1]); err != nil {
			t.Fatal(err)
		}
	}
	cmsMatches := vmOtherPCNext.FindBySiteKey("http://localhost/web/demo-cms/logon.php")
	if len(cmsMatches) != 3 {
		t.Fatalf("expected 3 demo-cms users, got %d", len(cmsMatches))
	}
	if exact, ok := vmOtherPCNext.FindExact("http://localhost/web/demo-cms/logon.php", "writer"); !ok || exact.Password != "1234" {
		t.Fatalf("FindExact failed for writer: %+v ok=%v", exact, ok)
	}

	// Delete site1 entry; site2 must remain intact.
	if err := vmOtherPCNext.Delete("http://localhost/site1/admin/login.php", "user@example.com"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(vmOtherPCNext.FindBySiteKey("http://localhost/site1/admin/login.php")) != 0 {
		t.Fatalf("expected site1 deleted")
	}
	if len(vmOtherPCNext.FindBySiteKey("http://localhost/site2/admin/login.php")) != 1 {
		t.Fatalf("expected site2 preserved")
	}
}
