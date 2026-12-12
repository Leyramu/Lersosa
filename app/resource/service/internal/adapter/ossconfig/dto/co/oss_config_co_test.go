package co

import "testing"

func TestOssConfigListAndDefaultRepliesDoNotExposeSecretKey(t *testing.T) {
	const secret = "sensitive-value"

	page := NewPageOssConfigReply([]*OssConfigPageCo{{SecretKey: secret}}, 1)
	if got := page.GetRows()[0].GetSecretKey(); got != "" {
		t.Fatalf("page reply exposed secret key: %q", got)
	}

	defaultConfig := NewGetDefaultOssConfigReply(&OssConfigGetCo{SecretKey: secret})
	if got := defaultConfig.GetSecretKey(); got != "" {
		t.Fatalf("default reply exposed secret key: %q", got)
	}
}

func TestGetOssConfigReplyIncludesCredentialsForEditing(t *testing.T) {
	reply := NewGetOssConfigReply(&OssConfigGetCo{AccessKey: "test-access", SecretKey: "test-secret"})
	if reply.GetAccessKey() != "test-access" || reply.GetSecretKey() != "test-secret" {
		t.Fatal("detail reply omitted credentials required by the edit form")
	}
}
