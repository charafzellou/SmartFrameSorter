# SmartFrameSorter

SmartFrameSorter is an offline command-line image and MP4 video sorter written in Go. It groups visually similar files per person, then copies and renames them into new folders without changing the originals.

It compares perceptual fingerprints (perceptual hash, greyscale structure, edge directions and colour). It does not do face recognition, subject or background detection, or any other semantic recognition, and it uses no cloud service.

## Status

The target platform is Windows x64. No release has been published yet, and `smart-frame-sorter.exe` is not committed, so build it from source first. Video sorting depends on `ffmpeg.exe` and `ffprobe.exe`, which are included in [`ffmpeg/`](ffmpeg/). The Go code compiles on other systems, but MP4 processing looks only for the `.exe` tool names, and other systems are not tested.

## Build

Requires Go 1.24 or newer. The one dependency (`golang.org/x/image`) is included in the repository.

```powershell
go build -trimpath -ldflags="-s -w" -o smart-frame-sorter.exe ./src
```

## Sort a folder

1. Keep `smart-frame-sorter.exe`, `Sort Images.bat` and the `ffmpeg` folder together, in the folder that holds the media.
2. Start each filename with a person's name followed by `_` or a space, for example `alice_beach_edit1.jpeg` or `bob house 04.mp4`. Files without a separator are skipped.
3. Double-click `Sort Images.bat`, or run the program:

```powershell
# Show the proposed names without creating anything
.\smart-frame-sorter.exe -dry-run

# Sort another folder with stricter grouping
.\smart-frame-sorter.exe -source D:\Media\ToSort -threshold 0.15
```

Only files directly inside the source folder are read. Files are compared only with files of the same person and the same media type.

| Option | Default | Meaning |
| --- | --- | --- |
| `-source` | `.` | Folder to read |
| `-image-output` | `output-images` | Image destination, relative to the source folder |
| `-video-output` | `output-videos` | Video destination, relative to the source folder |
| `-threshold` | `0.18` | Between 0 and 1; smaller is stricter. Useful range 0.12 to 0.26 |
| `-delimiter` | `auto` | `auto`, `underscore` or `space` |
| `-ffmpeg-dir` | auto-detected | Folder with `ffmpeg.exe` and `ffprobe.exe` |
| `-dry-run` | off | Print the grouping only |
| `-output` | not set | Deprecated alias for `-image-output` |

## Output

Copies are named `person_X_Y.ext`, where `X` is the group and `Y` the position within it. Each output folder gets `manifest.csv` and a local `groups.html` gallery; skipped files are listed in `skipped.txt`. The program refuses to write into a non-empty output folder.

## Supported files

Images: JPEG, PNG, WebP, TIFF, BMP and GIF (first frame only). JPEG EXIF orientation is applied.

Video: MP4 only, compared using frames taken at 10%, 50% and 90% of the duration. Which codecs decode depends on the FFmpeg build; the bundled one is a reduced, network-disabled FFmpeg 8.1.2.

## Tests

```powershell
go test ./...
```

Run them on Windows: they execute the bundled `ffmpeg.exe` and check the pinned SHA-256 of the FFmpeg programs and source archive. The end-to-end MP4 test is skipped unless a full FFmpeg build is available to create sample videos (`C:\ffmpeg\bin\ffmpeg.exe`, or the path in `SMARTFRAMESORTER_TEST_FIXTURE_FFMPEG`).

## Documentation

[User guide](Docs/USER_GUIDE.md), [command-line reference](Docs/CLI_REFERENCE.md), [technical overview](Docs/TECHNICAL_OVERVIEW.md), [development](Docs/DEVELOPMENT.md), [release process](Docs/RELEASING.md), [contributing](CONTRIBUTING.md), [security policy](SECURITY.md).

## Licence

Original code is licensed under [GNU AGPL-3.0-or-later](LICENSE). The code in `third_party/` and `vendor/` keeps its BSD-style Go licence. The bundled FFmpeg programs are separate works under GPL-3.0-or-later, with source in `release/sources/`. See [third-party notices](THIRD_PARTY_NOTICES.md) and the [SPDX SBOM](sbom.spdx.json). Codec patent obligations vary by jurisdiction and use.
