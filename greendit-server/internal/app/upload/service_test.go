package upload

import (
	"context"
	"io"
	"strings"
	"testing"
)

type uploadRepoStub struct {
	uploadImageFn       func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error)
	uploadFileFn        func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error)
	deleteFileFn        func(ctx context.Context, userID uint, fileURL string) error
	getSupportedTypesFn func(ctx context.Context) map[string][]string
}

func (s *uploadRepoStub) UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
	return s.uploadImageFn(ctx, userID, file, fileName, size)
}
func (s *uploadRepoStub) UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
	return s.uploadFileFn(ctx, userID, file, fileName, size, category)
}
func (s *uploadRepoStub) DeleteFile(ctx context.Context, userID uint, fileURL string) error {
	return s.deleteFileFn(ctx, userID, fileURL)
}
func (s *uploadRepoStub) GetSupportedTypes(ctx context.Context) map[string][]string {
	return s.getSupportedTypesFn(ctx)
}

func TestUploadService_ValidatesAndNormalizesInputs(t *testing.T) {
	repo := &uploadRepoStub{
		uploadImageFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
			if fileName != "Avatar.PNG" {
				t.Fatalf("expected trimmed image name Avatar.PNG, got %s", fileName)
			}
			return "img-url", nil
		},
		uploadFileFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
			if fileName != "Doc.PDF" {
				t.Fatalf("expected trimmed file name Doc.PDF, got %s", fileName)
			}
			if category != "document" {
				t.Fatalf("expected normalized category document, got %s", category)
			}
			return "file-url", nil
		},
		deleteFileFn: func(ctx context.Context, userID uint, fileURL string) error {
			return nil
		},
		getSupportedTypesFn: func(ctx context.Context) map[string][]string {
			return map[string][]string{"image": {".png"}}
		},
	}
	svc := NewService(repo)

	if _, err := svc.UploadImage(context.Background(), 1, strings.NewReader("x"), " Avatar.PNG ", 1024); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.UploadFile(context.Background(), 1, strings.NewReader("x"), " Doc.PDF ", 1024, " DOCUMENT "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.DeleteFile(context.Background(), 1, "https://x/y.png"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := svc.GetSupportedTypes(context.Background()); len(got) != 1 {
		t.Fatalf("unexpected supported types: %+v", got)
	}
}

func TestUploadService_RejectsInvalidInputs(t *testing.T) {
	repo := &uploadRepoStub{
		uploadImageFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
			t.Fatalf("upload image should not be called")
			return "", nil
		},
		uploadFileFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
			t.Fatalf("upload file should not be called")
			return "", nil
		},
		deleteFileFn: func(ctx context.Context, userID uint, fileURL string) error {
			t.Fatalf("delete should not be called")
			return nil
		},
		getSupportedTypesFn: func(ctx context.Context) map[string][]string { return nil },
	}
	svc := NewService(repo)

	if _, err := svc.UploadImage(context.Background(), 1, strings.NewReader("x"), "bad.exe", 10); err == nil {
		t.Fatalf("expected image validation error")
	}
	if _, err := svc.UploadFile(context.Background(), 1, strings.NewReader("x"), "bad.exe", 10, "document"); err == nil {
		t.Fatalf("expected file validation error")
	}
	if err := svc.DeleteFile(context.Background(), 1, " "); err == nil {
		t.Fatalf("expected delete validation error")
	}
}
