# Konawalls
> CLI Tool for quick wallpapers installation

**`config.json` schema**
```jsonc
{
    "tags": ["konata_izumi"],
    "limit": 100, // count of arts from the provider
    "savePath": "~/Pictures/",
    "executeAfter": null, // wallpaper installation cmd ($KONAWALL_PATH env is set to the saved file path)
    "defaultProvider": "konachan", // or a list: ["konachan", ...]
    "providers": [
        {
            "danbooru": { // for example (danbooru is already added in defaults providers, no need to add this in your config)
                "tags": ["rating:g"], // tags whichs will added ESPECIALLY for this provider, they'll added to main tags list(for example: filters against nsfw)
                
                "baseUrl": "https://danbooru.donmai.us", // domain without / at the end
                "apiPath": "/posts.json", // path to posts API
                "apiKey": null, // "..." if your provider requires auth
                "apiUser": null,

                // settings of a provider API structure, data keys and etc
                "imageField": "file_url", // post image-url key name
                "idField": "id", // post id key name
                "tagsField": "tag_string", // tags http arg name
                
                "nesting": null, // "..." if posts info contained in additional key (api gives not list but an object with smt like {"posts": []})
                "postUrlTemplate": "/posts/{id}", // post link template
                "limit": 150
            }, 
            "yandere": {
                "tags": ["s"] // and you can customize settings even a little bit
            }
        }
    ]
}
```

### Installing
To build & install use: `make build-install` (go build & symlinking)\
To bare build or bare install use: `make build` and `make install`

### Windows

Go 1.26+ is required. With PowerShell in the repo root:

```
.\build.ps1            # builds konawalls.exe
.\build.ps1 -Install   # also copies it to %USERPROFILE%\.local\bin\konawalls.exe
.\konawalls.exe version
```

On Windows the config lives at `%APPDATA%\konawalls\config.json` (Linux keeps `~/.config/konawalls/config.json`). `~/` in `savePath` resolves to the user home. The default save path is `Pictures`. `executeAfter` runs through `cmd.exe /C` (on Linux through `bash -c`), with `KONAWALL_PATH` available in the environment. Add `%USERPROFILE%\.local\bin` to `PATH` if you want to call `konawalls` from anywhere.

Run the test suite with `go test ./...` (or `go vet ./...` for static checks).

### Advanced usage
Konawalls also supports **config override arguments** via `--`/`-`\
You can override your config options.\
> `konawalls get --provider safebooru --tags konata_izumi`\
> `konawalls get --limit 150`\
> `konawalls get -h` to see all the args

### Nix support
The repo has a **flake**: package, devshell, NixOS and home-manager modules, and an overlay

- Build / run from source: `nix build .#konawalls` / `nix run .`
- Dev shell: `nix develop`
- Add the package via overlay:
  ```nix
  nixpkgs.overlays = [ inputs.konawalls.overlays.default ];
  ```
- **home-manager** module — installs konawalls and writes config to `~/.config/konawalls/config.json`:
  ```nix
  # flake-inputs: inputs.konawalls.homeManagerModules.default
  programs.konawalls = {
    enable = true;
    settings = {
      tags = [ "konata_izumi" ];
      limit = 100;
      savePath = "~/Pictures/";
      executeAfter = null;
      defaultProvider = "konachan";
      providers.konachan = {
        tags = [ "konata_izumi" "s" ];
        limit = 150;
      };
    };
  };
  ```
- nixos module (`inputs.konawalls.nixosModules.default`, option `services.konawalls`) — same `settings` schema; it writes the config to `/etc/konawalls/config.json` and installs a wrapper that seeds `~/.config/konawalls/config.json` from it on first run.
