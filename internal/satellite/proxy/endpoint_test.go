package proxy

import "testing"

func TestDescribeEndpointListReference(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path       string
		repository string
		reference  string
		manifests  bool
		blobs      bool
		referrers  bool
		tags       bool
	}{
		{path: "/v2/org/app/tags/list", repository: "org/app", tags: true},
		{path: "/v2/org/app/manifests/list", repository: "org/app", reference: "list", manifests: true},
		{path: "/v2/org/app/blobs/list", repository: "org/app", reference: "list", blobs: true},
		{path: "/v2/org/app/referrers/list", repository: "org/app", reference: "list", referrers: true},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			got := describeEndpoint(tt.path)
			if got.repository != tt.repository || got.reference != tt.reference {
				t.Fatalf("describeEndpoint(%s) = repo %q ref %q", tt.path, got.repository, got.reference)
			}
			if got.keywords.manifests != tt.manifests || got.keywords.blobs != tt.blobs ||
				got.keywords.referrers != tt.referrers || got.keywords.tags != tt.tags ||
				got.keywords.list != tt.tags {
				t.Fatalf("describeEndpoint(%s) keywords = %+v", tt.path, got.keywords)
			}
		})
	}
}
