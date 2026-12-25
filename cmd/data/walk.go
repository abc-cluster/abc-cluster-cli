package data

import (
	"context"
	"fmt"
	"time"

	minio "github.com/minio/minio-go/v7"

	"github.com/abc-cluster/abc-cluster-cli/internal/config"
)

// groupBucket is the bucket of the active user's group, which has the name of
// the group's namespace. An admin context belongs to no group and has none.
func groupBucket(ctx config.Context) (string, error) {
	group := ctx.NomadNamespace()
	if group == "" || group == "default" {
		return "", fmt.Errorf("this context belongs to no group, so it has no storage area of its own\n  Give an address: s3://<bucket>/")
	}
	return group, nil
}

// UserPrefix is the active user's own area in cluster storage: the one pipeline
// runs use by default.
func UserPrefix(ctx config.Context) (string, error) {
	bucket, err := groupBucket(ctx)
	if err != nil {
		return "", err
	}
	return "s3://" + bucket + "/user/" + storageUserSlug(ctx) + "/", nil
}

// WalkObjects calls fn for every object under an s3:// address. The key is
// relative to the bucket.
func WalkObjects(ctx context.Context, abcCtx config.Context, uri string, fn func(key string, size int64, modified time.Time)) error {
	bucket, prefix := parseBucketPath(uri)
	if bucket == "" {
		return fmt.Errorf("%q names no bucket", uri)
	}
	cl, err := newMinioClient(abcCtx)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for o := range cl.ListObjects(ctx, bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if o.Err != nil {
			return fmt.Errorf("list s3://%s/%s: %w", bucket, prefix, o.Err)
		}
		fn(o.Key, o.Size, o.LastModified)
	}
	return ctx.Err()
}
