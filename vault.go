//go:build windows

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	vaultLegacyHeader = "RIAV1"
	vaultEntropy      = "RiaBrowser-Vault-v1"
	vaultPBKDF2Iter   = 200000
	vaultKeyLen       = 32
)

var (
	ErrVaultLocked         = errors.New("vault is locked")
	ErrWrongMasterPassword = errors.New("wrong master password")
	ErrEmptyMasterPassword = errors.New("master password cannot be empty")
)

var (
	crypt32              = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtectData = crypt32.NewProc("CryptProtectData")
	procCryptUnprotect   = crypt32.NewProc("CryptUnprotectData")
	procLocalFree        = kernel32.NewProc("LocalFree")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

func dpapiProtect(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, nil
	}
	inBlob := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	entBytes := []byte(vaultEntropy)
	entBlob := dataBlob{cbData: uint32(len(entBytes)), pbData: &entBytes[0]}
	var outBlob dataBlob

	// CRYPTPROTECT_UI_FORBIDDEN = 0x1
	r, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&inBlob)),
		0,
		uintptr(unsafe.Pointer(&entBlob)),
		0,
		0,
		0x1,
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptProtectData failed: %w", err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(outBlob.pbData)))

	out := make([]byte, outBlob.cbData)
	copy(out, unsafe.Slice(outBlob.pbData, outBlob.cbData))
	return out, nil
}

func dpapiUnprotect(cipherBytes []byte) ([]byte, error) {
	if len(cipherBytes) == 0 {
		return nil, nil
	}
	inBlob := dataBlob{cbData: uint32(len(cipherBytes)), pbData: &cipherBytes[0]}
	entBytes := []byte(vaultEntropy)
	entBlob := dataBlob{cbData: uint32(len(entBytes)), pbData: &entBytes[0]}
	var outBlob dataBlob

	r, _, err := procCryptUnprotect.Call(
		uintptr(unsafe.Pointer(&inBlob)),
		0,
		uintptr(unsafe.Pointer(&entBlob)),
		0,
		0,
		0x1,
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptUnprotectData failed: %w", err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(outBlob.pbData)))

	out := make([]byte, outBlob.cbData)
	copy(out, unsafe.Slice(outBlob.pbData, outBlob.cbData))
	return out, nil
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2-HMAC-SHA256 using only Go stdlib.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)

	var blockIdx [4]byte
	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		binary.BigEndian.PutUint32(blockIdx[:], uint32(block))
		mac.Write(blockIdx[:])
		u := mac.Sum(nil)

		t := make([]byte, hashLen)
		copy(t, u)

		for i := 1; i < iter; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func aesGCMEncrypt(key, plaintext []byte) (nonce, ciphertext []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}
	ciphertext = gcm.Seal(nil, nonce, plaintext, nil)
	return nonce, ciphertext, nil
}

func aesGCMDecrypt(key, nonce, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != gcm.NonceSize() {
		return nil, ErrWrongMasterPassword
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrWrongMasterPassword
	}
	return plain, nil
}

// vaultFileV2 is the portable hybrid AES-256-GCM + optional local DPAPI wrapper stored in RiaBrowser.vault.
type vaultFileV2 struct {
	Version  int    `json:"v"`
	KDF      string `json:"kdf"`
	Iter     int    `json:"iter"`
	Salt     string `json:"salt"`
	Nonce    string `json:"nonce"`
	Data     string `json:"data"`
	DPAPIKey string `json:"dpapiKey,omitempty"`
}

// VaultEntry stores one credential keyed by exact origin + path so multiple apps on localhost never collide.
type VaultEntry struct {
	SiteKey  string `json:"siteKey"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// VaultPublicEntry is the password-free view exposed to the Settings UI.
type VaultPublicEntry struct {
	SiteKey  string `json:"siteKey"`
	Username string `json:"username"`
}

// NormalizeSiteKey strips query/fragment and normalizes scheme+host+path so distinct apps on localhost stay isolated.
func NormalizeSiteKey(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return ""
	}
	host := strings.ToLower(u.Host)
	p := u.Path
	if p == "" {
		p = "/"
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return scheme + "://" + host + p
}

// VaultManager manages the portable hybrid-encrypted RiaBrowser.vault file next to the executable.
type VaultManager struct {
	mu                sync.RWMutex
	path              string
	entries           []VaultEntry
	key               []byte // 32-byte AES-256 key when unlocked
	salt              []byte
	iter              int
	rememberLocal     bool
	hasMasterPassword bool
	locked            bool
	lockedEnvelope    *vaultFileV2
}

func NewVaultManager(vaultPath string) *VaultManager {
	vm := &VaultManager{
		path:          vaultPath,
		iter:          vaultPBKDF2Iter,
		rememberLocal: true,
	}
	_ = vm.Load()
	return vm
}

// Status returns "locked", "unlocked", or "uninitialized".
func (vm *VaultManager) Status() string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.locked {
		return "locked"
	}
	if vm.hasMasterPassword {
		return "unlocked"
	}
	return "uninitialized"
}

func (vm *VaultManager) IsLocked() bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.locked
}

func (vm *VaultManager) HasMasterPassword() bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.hasMasterPassword
}

func (vm *VaultManager) RememberLocal() bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.rememberLocal
}

// Load reads RiaBrowser.vault (supporting portable v2 hybrid format and legacy v1 DPAPI format).
func (vm *VaultManager) Load() error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	raw, err := os.ReadFile(vm.path)
	if err != nil {
		if os.IsNotExist(err) {
			vm.entries = nil
			vm.key = nil
			vm.locked = false
			vm.hasMasterPassword = false
			vm.lockedEnvelope = nil
			return nil
		}
		return err
	}

	text := strings.TrimSpace(string(raw))

	// Legacy v1 (DPAPI-only) migration compatibility
	if strings.HasPrefix(text, vaultLegacyHeader) {
		b64 := strings.TrimSpace(strings.TrimPrefix(text, vaultLegacyHeader))
		cipherBytes, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return err
		}
		plain, err := dpapiUnprotect(cipherBytes)
		if err != nil {
			return err
		}
		var entries []VaultEntry
		if err := json.Unmarshal(plain, &entries); err != nil {
			return err
		}
		vm.entries = entries
		vm.hasMasterPassword = false
		vm.locked = false
		vm.lockedEnvelope = nil
		return nil
	}

	// Portable v2 hybrid format (AES-256-GCM + PBKDF2-SHA256 + optional local DPAPI key wrap)
	var env vaultFileV2
	if err := json.Unmarshal([]byte(text), &env); err != nil || env.Version != 2 {
		return fmt.Errorf("invalid vault file format")
	}

	salt, err := base64.StdEncoding.DecodeString(env.Salt)
	if err != nil {
		return err
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return err
	}
	data, err := base64.StdEncoding.DecodeString(env.Data)
	if err != nil {
		return err
	}

	vm.hasMasterPassword = true
	vm.salt = salt
	vm.iter = env.Iter
	if vm.iter <= 0 {
		vm.iter = vaultPBKDF2Iter
	}

	// Try silent local unlock via DPAPI-wrapped key (succeeds on same Windows user, fails cleanly on another PC).
	if env.DPAPIKey != "" {
		if wrappedKey, decErr := base64.StdEncoding.DecodeString(env.DPAPIKey); decErr == nil {
			if localKey, unpErr := dpapiUnprotect(wrappedKey); unpErr == nil && len(localKey) == vaultKeyLen {
				if plain, gcmErr := aesGCMDecrypt(localKey, nonce, data); gcmErr == nil {
					var entries []VaultEntry
					if jsonErr := json.Unmarshal(plain, &entries); jsonErr == nil {
						vm.key = localKey
						vm.entries = entries
						vm.rememberLocal = true
						vm.locked = false
						vm.lockedEnvelope = nil
						return nil
					}
				}
			}
		}
	}

	// Moved to another PC/user or local remember disabled -> stay locked cleanly until user enters Master Password.
	vm.key = nil
	vm.entries = nil
	vm.rememberLocal = env.DPAPIKey != ""
	vm.locked = true
	envCopy := env
	vm.lockedEnvelope = &envCopy
	return nil
}

// Unlock decrypts a locked portable v2 vault with the user's Master Password.
// If rememberLocal is true, the derived key is re-wrapped with the current PC's DPAPI for silent future unlocks.
func (vm *VaultManager) Unlock(masterPassword string, rememberLocal bool) error {
	if masterPassword == "" {
		return ErrEmptyMasterPassword
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if !vm.locked || vm.lockedEnvelope == nil {
		return nil
	}

	env := vm.lockedEnvelope
	salt, err := base64.StdEncoding.DecodeString(env.Salt)
	if err != nil {
		return err
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return err
	}
	data, err := base64.StdEncoding.DecodeString(env.Data)
	if err != nil {
		return err
	}

	iter := env.Iter
	if iter <= 0 {
		iter = vaultPBKDF2Iter
	}
	derived := pbkdf2SHA256([]byte(masterPassword), salt, iter, vaultKeyLen)
	plain, err := aesGCMDecrypt(derived, nonce, data)
	if err != nil {
		return ErrWrongMasterPassword
	}

	var entries []VaultEntry
	if err := json.Unmarshal(plain, &entries); err != nil {
		return err
	}

	vm.key = derived
	vm.salt = salt
	vm.iter = iter
	vm.entries = entries
	vm.rememberLocal = rememberLocal
	vm.locked = false
	vm.lockedEnvelope = nil

	// Re-save so DPAPI key wrap reflects this PC and the user's rememberLocal preference.
	return vm.saveLocked()
}

// SetMasterPassword sets the initial Master Password (when none is set yet) and encrypts the vault in portable v2 format.
func (vm *VaultManager) SetMasterPassword(masterPassword string, rememberLocal bool) error {
	if strings.TrimSpace(masterPassword) == "" {
		return ErrEmptyMasterPassword
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.locked {
		return ErrVaultLocked
	}
	if vm.hasMasterPassword {
		return ErrWrongMasterPassword
	}

	return vm.applyNewMasterPasswordLocked(masterPassword, rememberLocal)
}

// ChangeMasterPassword verifies currentPassword in constant time before rotating to newPassword.
func (vm *VaultManager) ChangeMasterPassword(currentPassword, newPassword string, rememberLocal bool) error {
	if strings.TrimSpace(newPassword) == "" {
		return ErrEmptyMasterPassword
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.locked {
		return ErrVaultLocked
	}
	if !vm.hasMasterPassword {
		return vm.applyNewMasterPasswordLocked(newPassword, rememberLocal)
	}
	if currentPassword == "" || len(vm.salt) == 0 || len(vm.key) != vaultKeyLen {
		return ErrWrongMasterPassword
	}
	iter := vm.iter
	if iter <= 0 {
		iter = vaultPBKDF2Iter
	}
	checkKey := pbkdf2SHA256([]byte(currentPassword), vm.salt, iter, vaultKeyLen)
	if subtle.ConstantTimeCompare(checkKey, vm.key) != 1 {
		return ErrWrongMasterPassword
	}

	return vm.applyNewMasterPasswordLocked(newPassword, rememberLocal)
}

func (vm *VaultManager) applyNewMasterPasswordLocked(masterPassword string, rememberLocal bool) error {
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return err
	}
	key := pbkdf2SHA256([]byte(masterPassword), salt, vaultPBKDF2Iter, vaultKeyLen)

	vm.salt = salt
	vm.iter = vaultPBKDF2Iter
	vm.key = key
	vm.hasMasterPassword = true
	vm.rememberLocal = rememberLocal
	vm.locked = false
	vm.lockedEnvelope = nil

	return vm.saveLocked()
}

// Lock clears the active key and plaintext entries from memory (only effective when a Master Password is set).
func (vm *VaultManager) Lock() {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if !vm.hasMasterPassword {
		return
	}
	for i := range vm.key {
		vm.key[i] = 0
	}
	vm.key = nil
	vm.entries = nil
	vm.locked = true
	// Reload locked envelope from disk for future Unlock().
	if raw, err := os.ReadFile(vm.path); err == nil {
		var env vaultFileV2
		if json.Unmarshal(raw, &env) == nil && env.Version == 2 {
			vm.lockedEnvelope = &env
		}
	}
}

func (vm *VaultManager) saveLocked() error {
	plain, err := json.Marshal(vm.entries)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(vm.path), 0o755); err != nil {
		return err
	}

	var fileBytes []byte
	if vm.hasMasterPassword && len(vm.key) == vaultKeyLen {
		nonce, ciphertext, err := aesGCMEncrypt(vm.key, plain)
		if err != nil {
			return err
		}
		env := vaultFileV2{
			Version: 2,
			KDF:     "pbkdf2-sha256",
			Iter:    vm.iter,
			Salt:    base64.StdEncoding.EncodeToString(vm.salt),
			Nonce:   base64.StdEncoding.EncodeToString(nonce),
			Data:    base64.StdEncoding.EncodeToString(ciphertext),
		}
		if vm.rememberLocal {
			if wrapped, werr := dpapiProtect(vm.key); werr == nil {
				env.DPAPIKey = base64.StdEncoding.EncodeToString(wrapped)
			}
		}
		fileBytes, err = json.MarshalIndent(env, "", "  ")
		if err != nil {
			return err
		}
		fileBytes = append(fileBytes, '\n')
	} else {
		// Legacy fallback only if Upsert is called directly without setting a master password.
		cipherBytes, err := dpapiProtect(plain)
		if err != nil {
			return err
		}
		fileBytes = []byte(vaultLegacyHeader + "\n" + base64.StdEncoding.EncodeToString(cipherBytes) + "\n")
	}

	tmpPath := vm.path + ".tmp"
	if err := os.WriteFile(tmpPath, fileBytes, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, vm.path)
}

// canonicalSiteKey treats /dir/ and /dir/index.php or /dir/index.html as the same logical page.
func canonicalSiteKey(rawURL string) string {
	k := NormalizeSiteKey(rawURL)
	if k == "" {
		return ""
	}
	lower := strings.ToLower(k)
	for _, suffix := range []string{"/index.php", "/index.html", "/index.htm"} {
		if strings.HasSuffix(lower, suffix) {
			trimmed := k[:len(k)-len(suffix)]
			if strings.Count(trimmed, "/") == 2 {
				return trimmed + "/"
			}
			return trimmed
		}
	}
	return k
}

// FindBySiteKey returns all credentials matching the page (treating /dir and /dir/index.php identically).
func (vm *VaultManager) FindBySiteKey(rawURL string) []VaultEntry {
	want := canonicalSiteKey(rawURL)
	if want == "" {
		return nil
	}
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.locked {
		return nil
	}

	var out []VaultEntry
	for _, e := range vm.entries {
		if canonicalSiteKey(e.SiteKey) == want {
			out = append(out, e)
		}
	}
	return out
}

// FindExact looks up one specific saved credential by exact stored SiteKey and username.
func (vm *VaultManager) FindExact(siteKey, username string) (VaultEntry, bool) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.locked {
		return VaultEntry{}, false
	}
	for _, e := range vm.entries {
		if e.SiteKey == siteKey && strings.EqualFold(e.Username, username) {
			return e, true
		}
	}
	return VaultEntry{}, false
}

// NeedsSave reports whether (siteKey, username, password) is new or has a changed password.
func (vm *VaultManager) NeedsSave(rawURL, username, password string) bool {
	key := NormalizeSiteKey(rawURL)
	if key == "" || password == "" {
		return false
	}
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.locked {
		return true
	}
	for _, e := range vm.entries {
		if e.SiteKey == key && strings.EqualFold(e.Username, username) {
			return e.Password != password
		}
	}
	return true
}

// Upsert saves or updates a credential for the exact site path and persists the encrypted vault.
func (vm *VaultManager) Upsert(rawURL, username, password string) error {
	key := NormalizeSiteKey(rawURL)
	if key == "" || password == "" {
		return fmt.Errorf("invalid siteKey or empty password")
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.locked {
		return ErrVaultLocked
	}

	for i := range vm.entries {
		if vm.entries[i].SiteKey == key && strings.EqualFold(vm.entries[i].Username, username) {
			vm.entries[i].Username = username
			vm.entries[i].Password = password
			return vm.saveLocked()
		}
	}
	vm.entries = append(vm.entries, VaultEntry{
		SiteKey:  key,
		Username: username,
		Password: password,
	})
	sort.Slice(vm.entries, func(i, j int) bool {
		if vm.entries[i].SiteKey != vm.entries[j].SiteKey {
			return vm.entries[i].SiteKey < vm.entries[j].SiteKey
		}
		return vm.entries[i].Username < vm.entries[j].Username
	})
	return vm.saveLocked()
}

// Delete removes one saved credential from the vault.
func (vm *VaultManager) Delete(siteKey, username string) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.locked {
		return ErrVaultLocked
	}

	filtered := vm.entries[:0]
	for _, e := range vm.entries {
		if e.SiteKey == siteKey && strings.EqualFold(e.Username, username) {
			continue
		}
		filtered = append(filtered, e)
	}
	vm.entries = filtered
	return vm.saveLocked()
}

// ListPublic returns all saved siteKey + username pairs without passwords.
func (vm *VaultManager) ListPublic() []VaultPublicEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.locked {
		return nil
	}

	out := make([]VaultPublicEntry, 0, len(vm.entries))
	for _, e := range vm.entries {
		out = append(out, VaultPublicEntry{SiteKey: e.SiteKey, Username: e.Username})
	}
	return out
}
