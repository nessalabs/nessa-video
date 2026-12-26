# Third-party notices

reel includes or links the following software and fonts.

| Component | Use | Licence |
| --- | --- | --- |
| [Google Gen AI Go SDK](https://github.com/googleapis/go-genai) | Google Cloud Veo generation | Apache-2.0 |
| [Gemini API CLI v0.8.0](https://github.com/google-gemini/gemini-api-cli/releases/tag/v0.8.0) | Separate Homebrew resource for Google AI Studio | Apache-2.0, supplied in LICENSE-gemini-api |
| [ElevenLabs CLI v1.21.0](https://github.com/elevenlabs/cli/releases/tag/v1.21.0) | Separate Homebrew resource for optional sound and video generation | MIT, supplied in LICENSE-elevenlabs |
| Inter (Latin subset, weights 400, 500, 600) | Embedded font for the hairline theme | SIL Open Font License 1.1 |
| JetBrains Mono (Latin subset, weight 400) | Embedded font for the hairline theme | SIL Open Font License 1.1 |
| github.com/tdewolff/canvas | Vector drawing, text and rasterizing | MIT |
| github.com/qmuntal/gltf | glTF document schema and geometry accessor decoding | BSD-2-Clause |
| x264 | H.264 encoder, linked into the binary | GPL-2.0-or-later |
| github.com/gen2brain/aac-go (VisualOn AAC encoder) | AAC narration track, compiled into the binary | Apache-2.0 |
| github.com/alecthomas/chroma | Syntax highlighting lexers | MIT |
| star-tex.org/x/tex | TeX engine for maths | BSD-3-Clause |
| github.com/tdewolff/font (patched copy in third_party/) | Font parsing for text and maths | MIT |
| Latin Modern fonts (github.com/go-fonts/latin-modern) | Maths fonts | GUST Font License; Go package BSD-3-Clause |
| ptts, the Phonon runtime (github.com/gradium-ai/xn-ptts), with its Rust dependencies | Local narration, compiled into the binary through `internal/voice/phonon/native` | MIT or Apache-2.0; dependencies listed by `cargo tree` in that folder |
| Phonon 31M English model and voices (huggingface.co/gradium/phonon-31m-en, gradium/phonon-voices) | Downloaded into the cache on first use, not shipped in the binary | Apache-2.0 |
| resvg (benchmark only, not in the reel binary) | Comparison rasterizer in `cmd/bench` | Apache-2.0 or MIT |

The font files in `assets/fonts` are the Latin subsets published by
Fontsource. The SIL Open Font License allows bundling the fonts with
software. It does not allow selling the fonts on their own, and modified
versions may not use the reserved font names.

reel is GPL-2.0-or-later. The Apache-2.0 parts above are compatible with
version 3 of the GPL, so binaries that include them are distributed under
GPL-3.0-or-later terms.

Go module dependencies and their licences are listed in `go.sum` and can be
reviewed with `go list -m all`.

## github.com/qmuntal/gltf

BSD 2-Clause License

Copyright (c) 2018, Quim Muntal
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.