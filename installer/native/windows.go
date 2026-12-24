//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	shell32     = syscall.NewLazyDLL("shell32.dll")
	ole32       = syscall.NewLazyDLL("ole32.dll")
	advapi32    = syscall.NewLazyDLL("advapi32.dll")
	messageBox  = user32.NewProc("MessageBoxW")
	knownFolder = shell32.NewProc("SHGetKnownFolderPath")
	coFree      = ole32.NewProc("CoTaskMemFree")
	regCreate   = advapi32.NewProc("RegCreateKeyExW")
	regSet      = advapi32.NewProc("RegSetValueExW")
	regDelValue = advapi32.NewProc("RegDeleteValueW")
	regDelKey   = advapi32.NewProc("RegDeleteKeyW")
)

const registryPath = "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\{A3B5E922-60B4-4F52-A8B1-D402DF791510}_is1"
const (
	mbOK           = 0
	mbYesNo        = 4
	mbIconError    = 0x10
	mbIconInfo     = 0x40
	mbIconQuestion = 0x20
	mbDefaultNo    = 0x100
	idYes          = 6
)

func wide(s string) *uint16 {
	p, e := syscall.UTF16PtrFromString(s)
	if e != nil {
		panic(e)
	}
	return p
}
func notify(title, msg string, flags uint32) uintptr {
	p, q := wide(msg), wide(title)
	r, _, _ := messageBox.Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(q)), uintptr(flags))
	runtime.KeepAlive(p)
	runtime.KeepAlive(q)
	return r
}
func fail(err error) {
	notify(setupTitle, err.Error(), mbOK|mbIconError)
	os.Exit(1)
}
func folder(id syscall.GUID) (string, error) {
	var str *uint16
	r, _, _ := knownFolder.Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&str)))
	if int32(r) < 0 || str == nil {
		return "", fmt.Errorf("cannot locate Windows user folder (0x%08x)", uint32(r))
	}
	defer coFree.Call(uintptr(unsafe.Pointer(str)))
	n := 0
	for n < 32768 && *(*uint16)(unsafe.Add(unsafe.Pointer(str), n*2)) != 0 {
		n++
	}
	if n == 32768 {
		return "", fmt.Errorf("invalid Windows user folder length")
	}
	path := syscall.UTF16ToString(unsafe.Slice(str, n))
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("invalid Windows user folder")
	}
	return path, nil
}
func guid(a uint32, b, c uint16, d [8]byte) syscall.GUID {
	return syscall.GUID{Data1: a, Data2: b, Data3: c, Data4: d}
}
func localAppData() (string, error) {
	return folder(guid(0xf1b32785, 0x6fba, 0x4fcf, [8]byte{0x9d, 0x55, 0x7b, 0x8e, 0x7f, 0x15, 0x70, 0x91}))
}
func startPrograms() (string, error) {
	return folder(guid(0xa77f5d77, 0x2e2b, 0x44c3, [8]byte{0xa6, 0xa2, 0xab, 0xa6, 0x01, 0x05, 0x4a, 0x51}))
}
func desktop() (string, error) {
	return folder(guid(0xb4bfcc3a, 0xdb2c, 0x424c, [8]byte{0xb0, 0x29, 0x7f, 0xe9, 0x9a, 0x87, 0xc6, 0x41}))
}

type paths struct{ root, start, desk string }

func installationPaths() (paths, error) {
	l, e := localAppData()
	if e != nil {
		return paths{}, e
	}
	p, e := startPrograms()
	if e != nil {
		return paths{}, e
	}
	d, e := desktop()
	if e != nil {
		return paths{}, e
	}
	return paths{filepath.Join(l, "Programs", "RunnerForge"), filepath.Join(p, "RunnerForge", "RunnerForge.lnk"), filepath.Join(d, "RunnerForge.lnk")}, nil
}
func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
func hresult(r uintptr, operation string) error {
	if int32(r) < 0 {
		return fmt.Errorf("%s failed (0x%08x)", operation, uint32(r))
	}
	return nil
}

// Native IShellLinkW and IPersistFile: no PowerShell or external installer is required.
type comInterface struct{ methods *[21]uintptr }

func comMethod(obj *comInterface, index uintptr) uintptr { return obj.methods[index] }
func comRelease(obj *comInterface)                       { syscall.SyscallN(comMethod(obj, 2), uintptr(unsafe.Pointer(obj))) }
func comString(obj *comInterface, index uintptr, s string) error {
	p := wide(s)
	r, _, _ := syscall.SyscallN(comMethod(obj, index), uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	return hresult(r, "shortcut property")
}
func makeShortcut(path, target string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2)
	if e := hresult(r, "Initialize shell"); e != nil {
		return e
	}
	defer ole32.NewProc("CoUninitialize").Call()
	tail := [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}
	cls := guid(0x00021401, 0, 0, tail)
	iid := guid(0x000214f9, 0, 0, tail)
	persistIID := guid(0x0000010b, 0, 0, tail)
	var link *comInterface
	r, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&link)))
	if e := hresult(r, "Create shortcut"); e != nil {
		return e
	}
	if link == nil {
		return fmt.Errorf("shortcut interface missing")
	}
	defer comRelease(link)
	for _, a := range []struct {
		index uintptr
		value string
	}{{20, target}, {9, filepath.Dir(target)}, {7, "RunnerForge — Shadowrun Third Edition"}} {
		if e := comString(link, a.index, a.value); e != nil {
			return e
		}
	}
	icon := wide(target)
	r, _, _ = syscall.SyscallN(comMethod(link, 17), uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(icon)), 0)
	runtime.KeepAlive(icon)
	if e := hresult(r, "Shortcut icon"); e != nil {
		return e
	}
	var persist *comInterface
	r, _, _ = syscall.SyscallN(comMethod(link, 0), uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(&persistIID)), uintptr(unsafe.Pointer(&persist)))
	if e := hresult(r, "Shortcut persistence"); e != nil {
		return e
	}
	if persist == nil {
		return fmt.Errorf("shortcut file interface missing")
	}
	defer comRelease(persist)
	p := wide(path)
	r, _, _ = syscall.SyscallN(comMethod(persist, 6), uintptr(unsafe.Pointer(persist)), uintptr(unsafe.Pointer(p)), 1)
	runtime.KeepAlive(p)
	return hresult(r, "Save shortcut")
}

type regValue struct {
	typ     uint32
	data    []byte
	present bool
}

func queryReg(h syscall.Handle, name string) (regValue, error) {
	var typ, size uint32
	p := wide(name)
	e := syscall.RegQueryValueEx(h, p, nil, &typ, nil, &size)
	if errors.Is(e, syscall.ERROR_FILE_NOT_FOUND) {
		return regValue{}, nil
	}
	if e != nil {
		return regValue{}, e
	}
	if size > 1024*1024 {
		return regValue{}, fmt.Errorf("unusual registry value: %s", name)
	}
	data := make([]byte, size)
	var b *byte
	if len(data) > 0 {
		b = &data[0]
	}
	e = syscall.RegQueryValueEx(h, p, nil, &typ, b, &size)
	if e != nil {
		return regValue{}, e
	}
	return regValue{typ, data[:size], true}, nil
}
func regString(s string) regValue {
	u, _ := syscall.UTF16FromString(s)
	b := make([]byte, len(u)*2)
	for i, v := range u {
		b[i*2] = byte(v)
		b[i*2+1] = byte(v >> 8)
	}
	return regValue{1, b, true}
}
func regDWORD(v uint32) regValue {
	return regValue{4, []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}, true}
}
func (v regValue) text() string {
	if v.typ != 1 || len(v.data)%2 != 0 {
		return ""
	}
	u := make([]uint16, len(v.data)/2)
	for i := range u {
		u[i] = uint16(v.data[2*i]) | uint16(v.data[2*i+1])<<8
	}
	return syscall.UTF16ToString(u)
}
func setReg(h syscall.Handle, name string, value regValue) error {
	p := wide(name)
	if !value.present {
		r, _, _ := regDelValue.Call(uintptr(h), uintptr(unsafe.Pointer(p)))
		if r == 0 || r == 2 {
			return nil
		}
		return syscall.Errno(r)
	}
	var b *byte
	if len(value.data) > 0 {
		b = &value.data[0]
	}
	r, _, _ := regSet.Call(uintptr(h), uintptr(unsafe.Pointer(p)), 0, uintptr(value.typ), uintptr(unsafe.Pointer(b)), uintptr(len(value.data)))
	runtime.KeepAlive(value.data)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func openReg(access uint32) (syscall.Handle, error) {
	var h syscall.Handle
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(registryPath), 0, access, &h)
	return h, e
}
func deleteReg() error {
	r, _, _ := regDelKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(wide(registryPath))))
	if r == 0 || r == 2 {
		return nil
	}
	return syscall.Errno(r)
}
func registrationLocation() (string, error) {
	h, e := openReg(syscall.KEY_QUERY_VALUE)
	if errors.Is(e, syscall.ERROR_FILE_NOT_FOUND) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer syscall.RegCloseKey(h)
	v, e := queryReg(h, "InstallLocation")
	if e != nil {
		return "", e
	}
	if v.text() == "" {
		return "", fmt.Errorf("an existing RunnerForge uninstall registration has no installation location")
	}
	return v.text(), nil
}
func register(p paths) error {
	exe := filepath.Join(p.root, "RunnerForge.exe")
	un := filepath.Join(p.root, uninstallName)
	values := map[string]regValue{
		"DisplayName": regString("RunnerForge"), "DisplayVersion": regString(version), "Publisher": regString("NightLife"),
		"InstallLocation": regString(p.root), "DisplayIcon": regString(exe),
		"UninstallString": regString("\"" + un + "\""), "QuietUninstallString": regString("\"" + un + "\" --silent"),
		"NoModify": regDWORD(1), "NoRepair": regDWORD(1), "EstimatedSize": regDWORD(16384),
	}
	var h syscall.Handle
	var disposition uint32
	key := wide(registryPath)
	r, _, _ := regCreate.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(key)), 0, 0, 0, uintptr(syscall.KEY_QUERY_VALUE|syscall.KEY_SET_VALUE), 0, uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&disposition)))
	if r != 0 {
		return syscall.Errno(r)
	}
	previous := map[string]regValue{}
	rollback := func(err error) error {
		for n, v := range previous {
			if e := setReg(h, n, v); e != nil {
				err = fmt.Errorf("%w; registry restore: %v", err, e)
			}
		}
		syscall.RegCloseKey(h)
		if disposition == 1 {
			if e := deleteReg(); e != nil {
				err = fmt.Errorf("%w; registry cleanup: %v", err, e)
			}
		}
		return err
	}
	for n := range values {
		v, e := queryReg(h, n)
		if e != nil {
			return rollback(e)
		}
		previous[n] = v
	}
	for n, v := range values {
		if e := setReg(h, n, v); e != nil {
			return rollback(e)
		}
	}
	return syscall.RegCloseKey(h)
}
func ownsRegistration(p paths) error {
	loc, e := registrationLocation()
	if e != nil {
		return e
	}
	if loc == "" || !samePath(loc, p.root) {
		return fmt.Errorf("this RunnerForge installation is no longer registered")
	}
	h, e := openReg(syscall.KEY_QUERY_VALUE)
	if e != nil {
		return e
	}
	defer syscall.RegCloseKey(h)
	v, e := queryReg(h, "DisplayVersion")
	if e != nil {
		return e
	}
	un, e := queryReg(h, "UninstallString")
	if e != nil {
		return e
	}
	if v.text() != version || un.text() != "\""+filepath.Join(p.root, uninstallName)+"\"" {
		return fmt.Errorf("the registered installation is a different version or installer")
	}
	return nil
}
