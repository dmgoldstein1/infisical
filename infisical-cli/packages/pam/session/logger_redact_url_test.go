package session

import "testing"

func TestRedactLoggedURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "redacts SAS signature value but keeps other params",
			in:   "https://acct.blob.core.windows.net/c/f?sv=2023-01-01&sr=b&sig=AbCdEf123&api-version=2023-01-01",
			want: "https://acct.blob.core.windows.net/c/f?api-version=2023-01-01&sig=%5Bredacted%5D&sr=b&sv=2023-01-01",
		},
		{
			name: "redacts GCP api key",
			in:   "https://secretmanager.googleapis.com/v1/x?key=AIzaSecret",
			want: "https://secretmanager.googleapis.com/v1/x?key=%5Bredacted%5D",
		},
		{
			name: "redacts oauth code",
			in:   "https://login.example.com/cb?code=abc123&state=xyz",
			want: "https://login.example.com/cb?code=%5Bredacted%5D&state=xyz",
		},
		{
			name: "leaves benign query untouched",
			in:   "https://ec2.us-east-1.amazonaws.com/?Action=Describe",
			want: "https://ec2.us-east-1.amazonaws.com/?Action=Describe",
		},
		{
			name: "leaves URL without query untouched",
			in:   "https://kms.us-east-1.amazonaws.com/",
			want: "https://kms.us-east-1.amazonaws.com/",
		},
		{
			name: "unparseable input returned unchanged",
			in:   "https://exa mple.com/?sig=x",
			want: "https://exa mple.com/?sig=x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RedactLoggedURL(tt.in); got != tt.want {
				t.Fatalf("RedactLoggedURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
