# artifact-registry-goauth

Credential helper for Google Artifact Registry (Go modules) compatible with [Go's `GOAUTH` spec](https://pkg.go.dev/cmd/go#hdr-GOAUTH_environment_variable).

## Setup

1.  **Install:** `go install github.com/alexrjones/artifact-registry-goauth`.
2.  **Register:** Run `artifact-registry-goauth register` to add the command to the `GOAUTH` environment variable.
3.  **Add Locations:** Specify repository domains (e.g., `artifact-registry-goauth locations add https://us-go.pkg.dev`).

## Usage

| Command                          | Description                                                    |
|:---------------------------------|:---------------------------------------------------------------|
| **`token [url]`**                | Outputs access token data in the format expected by `GOAUTH`.  |
| **`refresh`**                    | Explicitly refreshes the access token.                         |
| **`register`**                   | Updates the `GOAUTH` environment variable to use this command. |
| **`locations add <locs...>`**    | Adds repository locations to authenticate.                     |
| **`locations remove <locs...>`** | Removes repository locations.                                  |
| **`locations show`**             | Lists all registered locations.                                |
| **`netrc`**                      | Toggles writing access token to `~/.netrc` on refresh.         |
