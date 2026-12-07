package main
import("crypto/sha256";"encoding/hex";"time")
type Manifest struct{Version string `json:"version"`;GeneratedAt string `json:"generatedAt"`;Files map[string]string `json:"files"`}
func BuildManifest(files map[string][]byte)Manifest{out:=map[string]string{};for n,b:=range files{s:=sha256.Sum256(b);out[n]=hex.EncodeToString(s[:])};return Manifest{Version:"1",GeneratedAt:time.Now().UTC().Format(time.RFC3339),Files:out}}
