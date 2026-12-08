package main

import (
    "crypto/ed25519"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/json"
    "os"
    "path/filepath"
    "testing"
)

func TestVerifyManifestChecksSignatureAgainstAppPublicKey(t *testing.T) {
    pub, priv, err := ed25519.GenerateKey(rand.Reader)
    if err != nil { t.Fatal(err) }
    dir := t.TempDir()
    archive := filepath.Join(dir, "cloudy-1.4.7-windows-amd64.tar.gz")
    payload := []byte("standalone-cloudy-with-unm")
    if err := os.WriteFile(archive, payload, 0600); err != nil { t.Fatal(err) }
    digest := sha256.Sum256(payload)
    url := "https://github.com/handsomelong922/cloudy/releases/download/unm-v1.4.7/cloudy-1.4.7-windows-amd64.tar.gz"
    manifest := manifestFile{Version:"1.4.7", URL:url, Size:int64(len(payload)), Signature:base64.StdEncoding.EncodeToString(ed25519.Sign(priv,digest[:]))}
    b, err := json.Marshal(manifest)
    if err != nil { t.Fatal(err) }
    path := filepath.Join(dir, "update-windows-amd64.json")
    if err := os.WriteFile(path,b,0600); err != nil { t.Fatal(err) }
    if err := verifyManifest(pub,path,archive,"1.4.7",url); err != nil { t.Fatalf("valid archive rejected: %v",err) }
    otherPub,_,_ := ed25519.GenerateKey(rand.Reader)
    if err := verifyManifest(otherPub,path,archive,"1.4.7",url); err == nil { t.Fatal("accepted signature from another key") }
    if err := verifyManifest(pub,path,archive,"1.4.7","https://github.com/nya-owo/cloudy/other"); err == nil { t.Fatal("accepted upstream URL") }
    if err := os.WriteFile(archive,[]byte("corrupt"),0600); err != nil { t.Fatal(err) }
    if err := verifyManifest(pub,path,archive,"1.4.7",url); err == nil { t.Fatal("accepted modified archive") }
}
