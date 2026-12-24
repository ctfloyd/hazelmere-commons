package hz_client

import (
	"net/url"
	"testing"
)

func TestHttpRouteFromPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "uuid segment",
			path: "/v1/group/3fa85f64-5717-4562-b3fc-2c963f66afa6/progress",
			want: "/v1/group/{id}/progress",
		},
		{
			name: "uuid segment is case insensitive",
			path: "/v1/group/3FA85F64-5717-4562-B3FC-2C963F66AFA6/progress",
			want: "/v1/group/{id}/progress",
		},
		{
			name: "numeric segment",
			path: "/v1/user/12345",
			want: "/v1/user/{n}",
		},
		{
			name: "mode segment",
			path: "/m=hiscore_oldschool/index_lite.json",
			want: "/m={mode}/index_lite.json",
		},
		{
			name: "several uuids",
			path: "/v1/group/3fa85f64-5717-4562-b3fc-2c963f66afa6/user/9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
			want: "/v1/group/{id}/user/{id}",
		},
		{
			name: "no replacements",
			path: "/v1/snapshot",
			want: "/v1/snapshot",
		},
		{
			name: "root path",
			path: "/",
			want: "/",
		},
		{
			name: "empty path",
			path: "",
			want: "",
		},
		{
			name: "trailing slash",
			path: "/v1/user/12345/",
			want: "/v1/user/{n}/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := httpRouteFromPath(tt.path)
			if got != tt.want {
				t.Error("Expected", tt.want, "got", got)
			}
		})
	}
}

func TestHttpRouteFromPath_QueryStringIsNotPartOfTheRoute(t *testing.T) {
	u, err := url.Parse("https://api.example.com/v1/user/12345?days=7&verbose=true")
	if err != nil {
		t.Error(err)
	}

	got := httpRouteFromPath(u.Path)
	want := "/v1/user/{n}"

	if got != want {
		t.Error("Expected", want, "got", got)
	}
}
