package metadata

import (
	"context"
	"strings"

	"github.com/grpc-ecosystem/go-grpc-middleware/util/metautils"
	"google.golang.org/grpc/metadata"
)

// Metadata grpc元数据处理
type Metadata metautils.NiceMD

// New creates an MD from a given key-values map.
func New(mds ...map[string]string) Metadata {
	md := Metadata{}
	for _, m := range mds {
		for k, v := range m {
			md.Set(k, v)
		}
	}
	return md
}

// ExtractIncoming extracts an inbound metadata from the server-side context.
//
// This function always returns a Metadata wrapper of the metadata.MD, in case the context doesn't have metadata it returns
// a new empty Metadata.
func ExtractIncoming(ctx context.Context) Metadata {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return Metadata(metadata.Pairs())
	}
	return Metadata(md)
}

// ExtractOutgoing extracts an outbound metadata from the client-side context.
//
// This function always returns a Metadata wrapper of the metadata.MD, in case the context doesn't have metadata it returns
// a new empty Metadata.
func ExtractOutgoing(ctx context.Context) Metadata {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return Metadata(metadata.Pairs())
	}
	return Metadata(md)
}

// Clone performs a *deep* copy of the metadata.MD.
//
// You can specify the lower-case copiedKeys to only copy certain whitelisted keys. If no keys are explicitly whitelisted
// all keys get copied.
func (m Metadata) Clone(copiedKeys ...string) Metadata {
	newMd := Metadata(metadata.Pairs())
	for k, vv := range m {
		found := false
		if len(copiedKeys) == 0 {
			found = true
		} else {
			for _, allowedKey := range copiedKeys {
				if strings.EqualFold(allowedKey, k) {
					found = true
					break
				}
			}
		}
		if !found {
			continue
		}
		newMd[k] = make([]string, len(vv))
		copy(newMd[k], vv)
	}
	return newMd
}

// ToOutgoing sets the given Metadata as a client-side context for dispatching.
func (m Metadata) ToOutgoing(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(ctx, metadata.MD(m))
}

// ToIncoming sets the given Metadata as a server-side context for dispatching.
//
// This is mostly useful in ServerInterceptors..
func (m Metadata) ToIncoming(ctx context.Context) context.Context {
	return metadata.NewIncomingContext(ctx, metadata.MD(m))
}

// Get retrieves a single value from the metadata.
//
// It works analogously to http.Header.Get, returning the first value if there are many set. If the value is not set,
// an empty string is returned.
//
// The function is binary-key safe.
func (m Metadata) Get(key string) string {
	k := strings.ToLower(key)
	vv, ok := m[k]
	if !ok {
		return ""
	}
	return vv[0]
}

// Del retrieves a single value from the metadata.
//
// It works analogously to http.Header.Del, deleting all values if they exist.
//
// The function is binary-key safe.

func (m Metadata) Del(key string) Metadata {
	k := strings.ToLower(key)
	delete(m, k)
	return m
}

// Set sets the given value in a metadata.
//
// It works analogously to http.Header.Set, overwriting all previous metadata values.
//
// The function is binary-key safe.
func (m Metadata) Set(key string, value string) Metadata {
	if key == "" {
		return m
	}

	k := strings.ToLower(key)
	m[k] = []string{value}
	return m
}

// Add retrieves a single value from the metadata.
//
// It works analogously to http.Header.Add, as it appends to any existing values associated with key.
//
// The function is binary-key safe.
func (m Metadata) Add(key string, value string) Metadata {
	if key == "" {
		return m
	}

	k := strings.ToLower(key)
	m[k] = append(m[k], value)
	return m
}
