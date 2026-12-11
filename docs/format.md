# Schnapp working file format

**Format version: 15**

This document specifies the working file written and read by Schnapp: a PNG image that looks like a finished
screenshot in every viewer and carries all editable layers (annotations, crop and squeeze, the unmodified original) in
two private chunks. It is meant for developers who want to read, write or validate such files. It is normative; the
reference implementation is the Go package `internal/fileformat` of this repository, and
[`testdata/format/`](../testdata/format/) holds small example files that the implementation reproduces byte for byte
(`internal/fileformat/format_konform_test.go`).

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are used as in RFC 2119. "Writer" means a program that
produces a working file, "reader" one that consumes it. Where this text and the implementation differ, the
implementation is authoritative and this text is a defect to be fixed.

**Stability.** Until Schnapp 1.0.0 the format may still change incompatibly; every such change raises the format
version and changes this document in the same commit. From 1.0.0 on, every release reads all earlier format versions
(ADR-0006). The format version is independent of the program version.

Contents: [1 Overview](#1-overview) · [2 PNG container](#2-png-container) · [3 Chunk `snAP`](#3-chunk-snap-svg-document)
· [4 Chunk `snAO`](#4-chunk-snao-original-pixels) · [5 SVG document](#5-svg-document) · [6 Metadata](#6-metadata)
· [7 View: crop, squeeze, scale and effects](#7-view-crop-squeeze-scale-and-effects) · [8 Objects](#8-objects) · [9 Redaction](#9-redaction)
· [10 Limits](#10-limits-and-constants) · [11 Reader rules](#11-reader-rules) · [12 Writer rules](#12-writer-rules)
· [13 What is not stored](#13-what-is-not-stored) · [14 Examples](#14-examples-and-conformance)

## 1. Overview

A working file consists of three parts:

| Part | Where | Content |
|---|---|---|
| Visible image | ordinary PNG chunks (`IHDR`, `IDAT`, ...) | the *view*: original cropped and squeezed, annotations drawn in |
| Edit data | chunk `snAP` | zlib-compressed SVG document: metadata, crop, squeeze strips, annotation objects |
| Original | chunk `snAO` | the uncropped original pixels as a complete PNG datastream |

All coordinates in the SVG are **pixels of the original** (the `snAO` image), origin top left, x to the right, y
downwards. Annotations never change original pixels. The only operation that does is redaction (section 9).

A viewer that knows nothing about Schnapp shows the visible image and ignores both private chunks. A program that
changes the visible image's pixels MUST drop both chunks, because they would no longer match (see 2.2).

## 2. PNG container

### 2.1 Structure

The file is a PNG datastream as defined by the PNG specification (W3C, ISO/IEC 15948): the 8-byte signature
`89 50 4E 47 0D 0A 1A 0A`, then chunks (length, type, data, CRC-32), ending with `IEND`.

A working file written by Schnapp contains exactly these chunks, in this order:

```
IHDR  IDAT...  snAP  snAO  IEND
```

* The two private chunks MUST appear exactly once each and MUST precede `IEND`. A writer MUST place them after the last
  `IDAT` and SHOULD place `snAP` before `snAO`. Readers MUST accept them anywhere before `IEND` (the reference reader
  does not look at their position).
* The writer MUST NOT add other ancillary chunks that carry information about the machine, the user or the program
  (`tEXt`, `zTXt`, `iTXt`, `eXIf`, `tIME`, ...); the reference writer emits none (section 13).
* Nothing may follow `IEND`. A file with data after `IEND` that contains Schnapp chunks is damaged; a plain PNG
  (no Schnapp chunks) with trailing data is read like any other PNG.

### 2.2 Chunk names

| Name | Meaning | PNG property bits |
|---|---|---|
| `snAP` | SVG edit data | ancillary (`s` lower case), private (`n` lower case), reserved bit valid (`A` upper case), **unsafe to copy** (`P` upper case) |
| `snAO` | original pixels | the same |

"Unsafe to copy" is deliberate: a program that modifies the visible pixels without understanding the chunks MUST
NOT copy them to its output, otherwise a later reader would lay stale layers over a foreign edit.

### 2.3 Visible image

The visible image is any valid PNG image. Schnapp writes the view (section 7) with all annotations rendered, 8 bits per
channel, scaled to the output size (7.5). A writer SHOULD make its size equal the output size, which is the view size
computed in section 7.3 unless `s:skala` or a border or drop shadow (7.6) is set. A reader MUST NOT depend on the
visible image to reconstruct the document: the original comes from `snAO`, everything else from `snAP`. (The
reference reader does not compare the visible image with the view; it is only used by programs that open the file as a
plain picture.)

### 2.4 Plain PNG and damaged files

* A PNG with **neither** chunk is a plain image ("foreign file"); a reader treats its visible image as the original of a
  new document.
* A PNG with exactly one of the chunks, with a chunk twice, or with data after `IEND` together with Schnapp chunks is
  **damaged**. Readers MUST NOT guess the missing part. The visible image is still available as an ordinary picture.

## 3. Chunk `snAP`: SVG document

The chunk data is one **zlib stream** (RFC 1950: two-byte header, DEFLATE data, Adler-32 trailer, not raw DEFLATE)
whose decompressed content is the SVG document of section 5, encoded in UTF-8. The reference writer uses compression
level 9 (best compression), which yields the header bytes `78 DA`; readers MUST accept any valid zlib stream.

## 4. Chunk `snAO`: original pixels

The chunk data is a **complete, self-contained PNG datastream** (signature, `IHDR`, `IDAT`..., `IEND`) holding the
unchanged original image, without any Schnapp chunks of its own. It is the PNG as produced by an ordinary encoder; no
extra framing and no re-compression of the chunk. The reference writer encodes the original as a non-interlaced
8-bit image; readers SHOULD accept every PNG colour type and bit depth a standard decoder supports and MUST convert the
pixels to non-premultiplied 8-bit RGBA.

Its width and height MUST equal the `width` and `height` of the SVG root (section 5.1); otherwise the file is damaged.
The size limits of section 10 apply.

## 5. SVG document

The document is XML 1.0 in UTF-8, wellformed, using the SVG namespace as default namespace and one additional
namespace for Schnapp's own attributes and elements, written with the prefix `s`:

| Namespace | Prefix | Use |
|---|---|---|
| `http://www.w3.org/2000/svg` | (default) | root and presentation elements |
| `urn:x-schnapp:1` | `s` | edit data; the name identifies the format, nothing else |

Schnapp's data is carried only by attributes and elements in the Schnapp namespace (written below as `s:name`). SVG
presentation elements and attributes are an informative picture of the same content so that a generic SVG tool shows
something sensible; **a reader MUST ignore them** and MUST NOT resolve any reference in them (`href`, `url(...)`,
entities).

### 5.1 Skeleton

```xml
<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="urn:x-schnapp:1" s:format="15"
     width="64" height="48" viewBox="0 0 64 48">
  <metadata>
    <s:meta s:titel="..." s:autor="..." s:copyright="..." s:beschreibung="..." s:erstellt="..." s:quelle="..." s:bearbeitet="true">
      <s:schlagwort>keyword</s:schlagwort>
    </s:meta>
    <s:ansicht s:zuschnitt="0 0 64 48" s:kante="tear">
      <s:streifen s:zeilen="true" s:von="20" s:bis="25"/>
    </s:ansicht>
  </metadata>
  <image x="0" y="0" width="64" height="48" href="schnapp:original"/>
  <g s:ebene="objekte">
    <!-- objects, bottom to top -->
  </g>
</svg>
```

(The reference writer emits no whitespace between elements; the example is indented for reading.)

Root element `svg`:

| Attribute | Value | Required |
|---|---|---|
| `s:format` | format version, a decimal integer; this document describes `1` to `15` (version `15` only adds the properties `s:titel`, `s:copyright` and `s:beschreibung` of `s:meta`, 6; version `14` only allows decimals in `s:skala`, 7.5; version `13` only adds the object type `vieleck`, 8.13; version `12` only adds the attribute `s:flaeche` of the freehand stroke, 8.9; version `11` only adds the attribute `s:drehung` of box, text, step number and stamp, 8.12; version `10` only adds the attribute `s:rand` of arrow, freehand stroke, text and step number, 8.11; version `9` only gives `s:umbruch` of the text its effect, 8.3; version `8` only adds the attributes `s:rahmen`, `s:ecken` and `s:bildschatten` of `s:ansicht`, 7.6; version `7` only adds the attribute `s:skala` of `s:ansicht`, 7.5; version `6` only allows a crop beyond the original, 7.1, and adds the attribute `s:leinwand` of `s:ansicht`; version `5` only adds the attribute `s:aussen` of the box, 8.2; version `4` only adds the object type `stempel`, 8.10; version `3` only adds the object type `freihand`, 8.9; version `2` only adds the object type `lupe`, 8.7, the attribute `s:spitze` of the text, 8.3, the attributes `s:ende`/`s:anfang` of the arrow, 8.1, the attribute `s:strichart` of arrow, box and magnifier, 8.8, the layer attributes `s:schatten`, `s:gruppe` and `s:mischung`, 8.5, and the attribute `s:form` of box, magnifier and text, 8.2, 8.7 and 8.3; writers use the lowest version that carries the content, section 12) | MUST |
| `width`, `height` | size of the original in pixels, plain decimal integers without unit | MUST |
| `viewBox` | `0 0 <width> <height>` | writer MUST, reader ignores |
| `xmlns`, `xmlns:s` | the namespaces above | writer MUST |

* `image` with `href="schnapp:original"` marks where the original sits. It has no data of its own: the pixels are in
  `snAO`. Writers MUST include it (`x="0" y="0"` and the original's `width`/`height`); readers MUST ignore it and
  MUST NOT try to load anything from `href`.
* `g` with the attribute `s:ebene` (value `objekte`) is the object layer (section 8). Writers MUST emit it even when it is empty.
* The names of the `s:` items are German identifiers (`ansicht` = view, `zuschnitt` = crop, `streifen` = strip,
  `zeilen` = rows, `von`/`bis` = from/to, `ebene` = layer, `typ` = type, ...). They are part of the format and are not
  translated.

### 5.2 Value syntax

| Kind | Syntax | Notes |
|---|---|---|
| number | decimal floating point as written by the shortest round-trip form, e.g. `2.5`, `-1`, `1e-05`, `1e+06` | characters only digits, `.`, `-`, `e`, `E`, and `+` directly after the exponent mark; readers MUST accept any such decimal float, including exponent notation, and MUST reject everything else (a leading `+`, `NaN`, `Inf`, hexadecimal floats, `_`, white space) |
| integer | optional minus sign, decimal digits | no `+`, no white space, no decimal point |
| boolean | `true` or `false` | a reader treats every value other than `true` as false |
| point | `x,y` (two numbers, one comma, no spaces) | |
| area | `x0,y0 x1,y1` (two points, one space) | `x0 <= x1` and `y0 <= y1` |
| colour | `#rrggbbaa`, exactly 8 hexadecimal digits, no white space | red, green, blue, alpha; **non-premultiplied**, 8 bits each; `aa` = `00` transparent, `ff` opaque; writers use lower case, readers accept both |
| stroke | `<colour> <width>` (one space) | `width` is a number in original pixels |
| rectangle | `x0 y0 x1 y1` (four integers separated by single spaces, nothing before, between or after) | half-open: `[x0,x1) x [y0,y1)` |

Colours carry no colour-space tag; pixel values are used as stored. Units are always pixels of the original.

Presentation attributes (`fill`, `stroke`, `fill-opacity`, ...) split a colour into `#rrggbb` and an opacity; they are
informative only.

## 6. Metadata

`s:meta` (inside `metadata`) is optional for readers; writers MUST emit it. Attributes are optional unless noted:

| Attribute | Value |
|---|---|
| `s:titel` | title of the image, free text in one line, at most 200 characters (format version 15) |
| `s:autor` | free text in one line, at most 200 characters; written only if the user set an author |
| `s:copyright` | copyright notice, free text in one line, at most 200 characters (format version 15) |
| `s:beschreibung` | description, free text of at most 2000 characters; line breaks are written as `&#xA;` (format version 15) |
| `s:erstellt` | creation time, RFC 3339, UTC with second resolution, e.g. `2026-01-02T03:04:05Z`; omitted if unknown |
| `s:quelle` | name of the application whose window was captured, if known (not the program that wrote the file); omitted if unknown |
| `s:bearbeitet` | `true` if the file was edited after capture; writers MUST emit it |

Characters are counted as Unicode code points. `s:titel`, `s:autor` and `s:copyright` contain no control characters;
`s:beschreibung` contains none except the line feed (U+000A). Control characters here are U+0000–U+001F, U+007F–U+009F,
U+2028 and U+2029. None of the four starts or ends with white space; white space here is every code point with the
Unicode property White_Space: U+0009–U+000D, U+0020, U+0085, U+00A0, U+1680, U+2000–U+200A, U+2028, U+2029, U+202F,
U+205F and U+3000. A value that breaks these rules makes the file **damaged**, except `s:autor` in a file with
`s:format` below 15: there it was free text, so readers turn tab and line breaks (U+0009, U+000A, U+000D) into a space,
remove the other control characters (U+0000–U+001F, U+007F–U+009F, U+2028, U+2029) and invalid UTF-8, trim white
space and cut it to 200 characters. Readers ignore `s:titel`, `s:copyright` and `s:beschreibung` in a
file with `s:format` below 15. Writers write the four only when they are not empty.

Child elements `s:schlagwort` hold one keyword each as character data (leading and trailing white space is part of
the keyword). Order is preserved.

## 7. View: crop, squeeze, scale and effects

The *view* is what the visible image shows. It is derived from the original in two steps: **crop**, then **squeeze**.

### 7.1 Element `s:ansicht`

`s:ansicht` is REQUIRED (a file without it is damaged). Attributes:

| Attribute | Value |
|---|---|
| `s:zuschnitt` | rectangle `x0 y0 x1 y1` of the original that stays visible. The whole image is `0 0 <width> <height>`. From format version 6 it may reach beyond the original (a *margin*, 7.4). |
| `s:kante` | style of the edge drawn at every squeeze seam (7.2): `tear` (torn paper), `wave` or `zigzag`. Writers SHOULD emit it; files without it remain valid version-1 files, and readers treat a missing value as `zigzag`. |
| `s:leinwand` | OPTIONAL, format version 6 and later: colour (5.2) of the margin (7.4). Missing, invalid or in a file below version 6: transparent. Writers emit it if the colour is not fully transparent, also without a margin (a later margin takes it) |
| `s:skala` | OPTIONAL, format version 7 and later: output scale in percent (7.5), from `min_scale` to `max_scale`: an integer, from format version 14 on also a decimal number with a point and 1 to 4 digits after it (`62.5`, `66.65`), no sign, no exponent. Missing, malformed, out of range, a decimal in a file below version 14 or any value below version 7: `100`. Writers emit it only if it is not `100`, without trailing zeros |
| `s:rahmen` | OPTIONAL, format version 8 and later: image border (7.6), `WIDTH COLOUR` — an integer from 1 to `max_border` and a colour (5.2). Missing, invalid or in a file below version 8: no border |
| `s:ecken` | OPTIONAL, format version 8 and later: corner radius of the image outline (7.6), an integer from 1 to `max_corner_radius`. Missing, invalid or in a file below version 8: square corners |
| `s:bildschatten` | OPTIONAL, format version 8 and later: drop shadow of the image (7.6), `ANGLE LENGTH SOFTNESS COLOUR` as `s:schatten` (8.5). Missing, invalid or in a file below version 8: no shadow |

The rectangle MUST be non-empty. In a file below format version 6 it MUST lie within the original (a reader treats
the file as damaged otherwise). From version 6 on it MUST overlap the original with positive area and may reach beyond
it, by at most `max_side` on each side; the view (7.3) MUST NOT be wider or higher than `max_side` nor larger than
`max_pixels`, and neither MUST the *full view*: the smallest rectangle around the original and the crop, with the same
strips removed (what an editor shows while cropping). A reader canonicalises reversed corners (`x0 > x1`); writers MUST write the smaller value first.

`s:kante` is presentation of the document, not of a single seam. If it is missing (files written before the attribute
existed) or holds any other value (including other letter case or an empty value, or a style of a later version), a
reader MUST use `zigzag` and MUST NOT treat the file as damaged. Adding the attribute did not change the format
version: a reader that does not know it ignores it (section 11, rule 3).

### 7.2 Element `s:streifen` (squeeze strips)

Zero or more `s:streifen` children of `s:ansicht` remove parts of the cropped image ("squeeze"). Schnapp draws an edge
in the style `s:kante` at every seam inside the view; that edge is a rendering, not stored data.

Informative: the edge follows a centre line `f(t)` across the seam, `t` running along it, in view pixels:
`tear` = `0.9 x (2.6 sin(2πt/71 + 0.3) + 1.6 sin(2πt/29 + 1.9) + 1.0 sin(2πt/13 + 4.1) + 0.6 sin(2πt/7.3 + 2.2)
+ 0.35 sin(2πt/3.1 + 5.7))` sampled every pixel, `wave` = `4 sin(2πt/32)` sampled every 2 pixels, `zigzag` = ±4 with
a tooth width of 16. Around the line lies a transparent gap 16 pixels wide: the image and annotations under it are not
drawn, so the visible image carries an alpha channel there (a JPEG export fills the gap with white). The edges of both
image parts look like torn paper: a light fibre fringe of about 1.6 pixels and a slight darkening, plus a fine
semi-transparent shadow of the upper or left part into the gap, built from a few semi-transparent bands of the same
shape. All sizes grow by an integer factor on large images.

| Attribute | Value |
|---|---|
| `s:zeilen` | `true`: the strip removes rows `[s:von, s:bis)` (the image becomes lower); `false`: it removes columns (the image becomes narrower) |
| `s:von`, `s:bis` | integers in pixels of the original, `0 <= von < bis <= height` (rows) or `<= width` (columns) |

* Strips of the same axis MUST NOT overlap; touching (`bis` of one equal to `von` of the next) is allowed.
* Writers MUST write column strips first, then row strips, each ordered by ascending `s:von`. Readers MUST accept
  any order and sort.
* A strip may reach beyond the crop rectangle; only the part inside the crop has an effect.
* The view MUST NOT become empty in either dimension.
* At most `max_stripes` strips, and `(row strips + 1) x (column strips + 1) <= max_tiles` (section 10).

### 7.3 View geometry

With crop `[cx0,cx1) x [cy0,cy1)`:

* view width = `(cx1 - cx0)` minus the total length of all column strips clipped to `[cx0,cx1)`;
* view height = `(cy1 - cy0)` minus the total length of all row strips clipped to `[cy0,cy1)`.

The view pixel `(vx, vy)` is the original pixel `(ox, oy)` where `ox` runs through the columns of the crop that lie in
no column strip, in order (likewise `oy` for rows). Objects keep their original coordinates. When an object is drawn
into the view, a point is mapped to `ox - cx0 - (removed columns before ox)`; a point inside a strip falls on the seam
(the strip's edge). An object reaching across a seam is cut there like the image, except an arrow (8.1), which joins its
two ends in the view.

### 7.4 Margin (format version 6)

If the crop reaches beyond the original, the view has a *margin*: the view pixels whose original pixel (7.3, the same
mapping continued outside the image) does not exist. Strips lie within the original and never remove margin. A
reader fills the margin with the colour `s:leinwand` (transparent if missing); it does not fill the transparent gap
of a squeeze seam (7.2) nor transparent pixels of the original. Objects in the margin are visible like anywhere else
in the crop. Redaction (section 9) only changes pixels of the original. Strips MUST leave at least one column and
one row of the original visible (a view of margin only is invalid). Example: `testdata/format/canvas`.

### 7.5 Output scale (format version 7)

`s:skala` sets the size of every picture of the document given to the outside (visible image, exports, clipboard,
print) as a percentage of the view, without changing the view or any coordinate. With `m` = `s:skala` x 10000 (an
integer, the scale in millionths): output width = `floor((view width x m + 500000) / 1000000)` (halves round up; for
an integer percentage the same as `floor((view width x s:skala + 50) / 100)`), output height likewise, each at least 1.
Decimals (format version 14) let a writer hit an exact pixel width (informative: Schnapp stores the value with the
fewest decimals that gives the width asked for, 62.5 for 40 of 64 pixels). With image effects (7.6) the
effect size takes the place of the view size, and the limits below also apply at `100`.
If that exceeds `max_side` or `max_pixels`, the output is
reduced to the largest size within the limits with the same aspect ratio (the attribute stays as stored). The scale is
presentation: an invalid value is not damage. The resampling filter is not part of the format (informative: Schnapp
repeats pixels for integer enlargement and uses Catmull-Rom otherwise). An SVG export keeps the `viewBox` in view
pixels (with image effects shifted and enlarged to the effect rectangle, 7.6) and sets `width`/`height` to the output
size. Examples: `testdata/format/scale`, `testdata/format/scale-exact` (decimals).

### 7.6 Image effects (format version 8)

`s:rahmen`, `s:ecken` and `s:bildschatten` (7.1) decorate every picture given to the outside, like `s:skala`, without
changing the view or any coordinate. All sizes are in view pixels. They are applied to the rendered view in this order,
before the output scale (7.5):

* **Border:** a band `WIDTH` pixels wide *outside* the view in the border colour; the view keeps its place at
  `(0, 0)`, the outline runs from `-WIDTH` to `view size + WIDTH`.
* **Corners:** the outline is a rectangle with corner radius `min(s:ecken, half its shorter side)`; the view itself is
  cut at the inner outline with radius `max(outer radius - WIDTH, 0)`, at most half its shorter side (as CSS
  `border-radius`). Pixels outside the outline are transparent.
* **Drop shadow:** the alpha of view and border, offset by the shadow vector of `s:bildschatten` rounded to whole
  pixels, blurred with a Gaussian of standard deviation `SOFTNESS / 2` and painted below in the shadow colour (8.5).

The picture grows to the smallest rectangle around the outline and the shadow, which reaches `ceil(1.5 x SOFTNESS) +
1` pixels beyond the offset outline; rounded corners alone do not change the size. The output size (7.5) is computed
from that size instead of the view size; the limits `max_side` and `max_pixels` then also apply at `100` percent. The
effects are presentation: an invalid value is not damage. Anti-aliasing and the exact blur are not part of the format
(informative: Schnapp samples corners 8 x 8 per pixel and approximates the Gaussian with three box filters). An SVG
export shifts the `viewBox` to the effect rectangle so that the view keeps its coordinates. Example:
`testdata/format/effects`.

## 8. Objects

All objects are children of `g s:ebene="objekte"` (readers accept an object element at any place outside another
object). Document order is stacking order: the first object is at the bottom, the last on top. Identifiers are not
stored; a reader assigns 1, 2, 3, ... in document order.

An object is the element that has the attribute `s:typ`. The value selects the type; an empty value is invalid (the file is damaged), and the root, `s:meta`, `s:ansicht`, `s:streifen` and `s:schlagwort` MUST NOT carry `s:typ` (a reader treats the file as damaged); **the `s:` attributes are the
object's complete data**. The element's children (`path`, `rect`, `text`, `circle`, ...) are presentation and are
ignored on reading. Coordinates in objects are original pixels and may lie partly outside the image, but each
coordinate MUST satisfy `|value| <= max_coordinate`.

Common rules: all attributes listed as required MUST be present; a missing or invalid attribute makes the file
damaged. Sizes and widths are numbers with `0 <= value <= max_size`.

### 8.1 `"pfeil"` arrow

A quadratic Bézier curve from `A` to `B` with control point `K`. A straight arrow has `K` at the midpoint of `A` and
`B`. Each end has its own head style; by default there is a filled triangle at `B` and no head at `A`. With no head at
either end the arrow is a plain line.

In the view (7.3) an arrow is not cut at a seam. `A` and `B` are mapped like any point, giving `A'` and `B'`; the
control point keeps its offset from the midpoint of the chord: `K' = (A' + B')/2 + (K - (A + B)/2)`. A straight arrow
stays straight across a seam. The stored values do not change.

| Attribute | Value |
|---|---|
| `s:a`, `s:b`, `s:k` | points: start, end, control point |
| `s:strich` | stroke: colour and width of the line and the heads |
| `s:ende` | OPTIONAL, format version 2 and later. Head at `B`: `triangle`, `narrow`, `notched`, `open`, `half`, `dot`, `diamond`, `square`, `bar` or `none`. Missing or any other value: `triangle`; writers omit it for `triangle` |
| `s:anfang` | OPTIONAL, format version 2 and later. Head at `A`, same values. Missing or any other value: `none`; writers omit it for `none` |
| `s:strichart` | OPTIONAL, format version 2 and later: line style of the line (8.8); the heads stay solid |
| `s:rand` | OPTIONAL, format version 10 and later: outline around line and heads (8.11) |

`s:ende` and `s:anfang` are part of format version 2: a writer emits `s:format="2"` if an arrow has a head other than
the defaults (section 12), so that a version-1 reader reports the file as newer instead of showing a different arrow. In
a file with `s:format="1"` they are unknown content (section 11, rule 3) and are ignored. The same holds for
`s:strichart` (8.8).

Informative (w = stroke width, all in original pixels): `triangle` is `3w + 5` long and `4.5w + 6` wide at its base;
`narrow` is `4w + 7` long and `3w + 4` wide; `notched` is `3.5w + 7` long and `4.5w + 7` wide with a notch cut `0.35`
of its length into the back; `open` is a chevron: the two legs of the triangle, each w thick, without the base; `half`
is the triangle with only one barb: for the unit direction `(dx, dy)` from the line to the end, the barb lies on the
side `(-dy, dx)` (with y pointing down: below an arrow that points right); `dot` is a disc of radius `1.5w + 3` centred on
the end; `diamond` is `4w + 8` long and `3w + 6` wide with its front corner on the end; `square` has a side of
`2.6w + 5`, centred on the end; `bar` is w thick and `5w + 6` long, centred on the end and across the direction. The line stops under the head, at
the point of the curve whose distance from the end equals the head's setback: the length for `triangle`, `narrow`
and `half`; for `notched` and `diamond` the point where the edges of the line meet the rear edges of the head; for
`open` `w/sin(a) + w/(2·tan(a))` with `a` the half angle at the tip; for `dot` `sqrt(r² − w²/4)`; for `square` half
its side; for `bar` `w/2`; the head's
direction is the chord from that point to the end. If the curve is shorter than a head, the line is left out.

Informative: the SVG export and the presentation in a work file draw an arrow with a head as the line (a stroke), one
polygon per head and, at an end without a head, a half disc. Head and half disc reach 1 pixel back into the line, so that
renderers that smooth each shape on its own leave no light seam; with a translucent colour these parts are drawn opaque
inside a group with `opacity`, so the overlap is covered once.

### 8.2 `"kasten"` box

| Attribute | Value |
|---|---|
| `s:bereich` | area of the box; `x0 <= x1`, `y0 <= y1` |
| `s:strich` | stroke of the outline, centred on the edge |
| `s:fuellung` | fill colour; alpha `00` means no fill |
| `s:eckradius` | corner radius, number `>= 0` |
| `s:strichart` | OPTIONAL, format version 2 and later: line style of the outline (8.8) |
| `s:form` | OPTIONAL, format version 2 and later: `ellipse` makes the box the ellipse inscribed in `s:bereich` (corner radius does not apply). Missing, any other value or in a version-1 file: a rectangle. Writers emit it only for `ellipse` |
| `s:drehung` | OPTIONAL, format version 11 and later: rotation about the centre of `s:bereich` (8.12); not on a spotlight |
| `s:aussen` | OPTIONAL, format version 5 and later: `true` makes the box a *spotlight*: its fill covers everything **outside** its outline up to the edge of the original, the inside stays untouched; the stroke outlines the bright area. Any other value, missing or in a file below version 5: a normal box. Writers emit it only as `true` |

Informative: the effective radius is `min(radius, min(w, h) / 2)`, and below 0.5 pixel the corners are square; the
rounding is circular, never elliptic.

`s:form` belongs to format version 2: a writer emits `s:format="2"` if any box has `s:form="ellipse"` (section 12). In a
version-1 file it is unknown content (section 11, rule 3) and is ignored. Informative: Schnapp writes an ellipse as an
`<ellipse>` element (`cx`, `cy`, `rx`, `ry`); readers take the data from the `s:` attributes and do not depend on the
element name. An ellipse whose area has no width or height is drawn like such a box (a bar). Schnapp draws the outline
from the ellipse sampled as a closed polyline, the chord deviating at most 0.02 pixel from the curve; a dashed or dotted
outline is laid out per quarter from vertex to vertex with half a dash, or a dot, at each vertex.

Spotlight (`s:aussen="true"`, format version 5): the darkened area is the rectangle of the original (united with
the crop if it reaches beyond the original, 7.4, and with `s:bereich`) minus the outline of the box — the rectangle, the rectangle with the effective corner radius, or the ellipse
— filled with `s:fuellung`; layer opacity and the other layer attributes apply to it as a whole. A reader that knows
version 5 MUST NOT draw the fill inside. Informative: Schnapp writes a spotlight as `<g>` holding a `<path>` with both
rings (`fill-rule="evenodd"`, the outline as arcs) and, if visible, the outline as a box without `s:` attributes; a
writer emits `s:format="5"` if any box has `s:aussen="true"` (section 12). The darkening reaches every visible part of the
image, wherever the bright area lies. A spotlight casts no shadow: its `s:schatten` is kept but not drawn.

### 8.3 `"text"` text

| Attribute | Value |
|---|---|
| `s:ort` | point: top-left corner of the text block (before padding) |
| `s:inhalt` | the text, see below |
| `s:grad` | font size in original pixels, `0 < grad <= max_font_size` |
| `s:farbe` | text colour |
| `s:hintergrund` | colour of the label behind the text; alpha `00` means none |
| `s:rand` | OPTIONAL, format version 10 and later: outline around the label, with `s:spitze` around body and tip (8.11) |
| `s:drehung` | OPTIONAL, format version 11 and later: rotation of the label (with `s:spitze` the body) about the centre of the label; `s:spitze` stays in original pixels (8.12) |
| `s:umbruch` | fixed width of a text field, number `>= 0`; `0` = free text (no wrapping). Applied from format version 9 on (wrapping below); in a file below version 9 a reader MUST treat it as `0` (earlier versions stored it without effect) |
| `s:schrift` | OPTIONAL. Font family name: 1 to 128 Unicode scalar values, not only white space, no control characters (Unicode category Cc: U+0000 to U+001F, U+007F to U+009F) and none of U+FFFD, U+FFFE, U+FFFF. Missing, empty, `Go`, or not a valid name: the built-in family Go; writers omit it for Go |
| `s:stil` | OPTIONAL. Words separated by spaces from `bold`, `italic`, `underline`, `strike`; unknown words are ignored. Missing: none |
| `s:ausrichtung` | OPTIONAL. Alignment of each line: `left`, `center` or `right`. Missing or any other value: `left` |
| `s:spitze` | OPTIONAL, format version 2 and later. Point (5.2): the tip of a speech bubble, in original pixels, which makes the text a callout (below). Missing: a plain text. In a file with `s:format="1"` the attribute is unknown content (section 11, rule 3) and is ignored, whatever it holds |
| `s:form` | OPTIONAL, format version 2 and later. Shape of a callout's body: `rounded`, `pill`, `ellipse` or `cloud` (below). Missing or any other value: the rectangle of the label. It only applies to a text with `s:spitze` and is ignored without it; writers emit it only with `s:spitze` and one of the four values. In a version-1 file it is ignored |

`s:inhalt` is the text as typed. Line feed (U+000A) separates lines. The value MUST be valid UTF-8 with at most
`max_text_chars` characters (Unicode scalar values) and MUST NOT contain control characters below U+0020 other than
tab, line feed and carriage return, nor U+FFFE or U+FFFF. Writers MUST escape line feed, carriage return and tab as
character references (`&#xA;`, `&#xD;`, `&#x9;`) so that XML attribute-value normalisation keeps them.

The three optional attributes `s:schrift`, `s:stil` and `s:ausrichtung` were added without changing the format version (like `s:kante`, 7.1): writers emit
them only when they differ from the default, a reader that does not know them ignores them (section 11, rule 3) and
shows the text in Go Regular, and no value of them makes a file damaged. The family is a name, never a path; a reader
that lacks the family sets the text in Go and SHOULD keep the name when it saves the file.

Informative: Schnapp sets the text in the named family (system fonts or the built-in Go and Go Mono) in the face
picked by `bold` and `italic`, falling back to the nearest available face of the family and to Go if the family is
missing; there is no shaping, only advance widths and pair kerning (from `GPOS`, otherwise the `kern` table),
scaled with `grad`. The first baseline lies `grad` below
`ort.y`, each further line `1.3 x grad` lower; each line is placed left, centred or right within the advance width
of the longest line; a tab is shown as four spaces. `underline` draws a bar from `0.1 x grad` below the baseline,
`strike` a bar centred `0.3 x grad` above it, both `max(1, 0.06 x grad)` thick and as wide as the line's advance.
The background label spans the measured text ink and bars plus `0.25 x grad` padding on every side. Example with all
three attributes: `testdata/format/text-style`.

**Text field (format version 9).** A text with `s:umbruch` greater than `0` is a text field of that fixed width: each
line of `s:inhalt` is broken into visible lines whose advance does not exceed the width. A line breaks at spaces; the
spaces at a break are dropped; a word that does not fit on a line of its own breaks between two characters; every
visible line holds at least one character; spaces never cause a break (they may hang beyond the width); line feeds stay.
Alignment places each visible line within the fixed width instead of the longest line, and the label spans the whole
width (`ort.x` to `ort.x + umbruch`) plus padding, besides the ink. The height follows the number of visible lines.
Informative: Schnapp measures with the advances and kerning described above; a reader with other font metrics may
break elsewhere. The presentation (section 5) carries the broken lines as written by Schnapp. Example:
`testdata/format/text-wrap`.

Informative: the reference writer's presentation (section 5) shows the alignment the same way as Schnapp's SVG
export. A centred or right-aligned text carries `text-anchor="middle"` or `"end"`, and the `x` of each line is the
middle or the end of that line as Schnapp sets it, so that an SVG viewer with a different font keeps the alignment; a
left-aligned text has no `text-anchor` and `x` at the line start. Like all presentation, readers ignore it.

**Callout (speech bubble).** A text with `s:spitze` is a callout; there is no separate object type. The tip may lie
anywhere inside the coordinate range (inside or outside the image and the label). `s:spitze` is part of format version
2: a writer emits `s:format="2"` if the document contains a magnifier, a text with `s:spitze`, an arrow with
`s:ende`/`s:anfang`, a stroke with `s:strichart`, a box, magnifier or text with `s:form` or an object with `s:schatten`, `s:gruppe` or `s:mischung` (section 12), and a
version-1 reader that meets a version-2 file reports it as newer instead of dropping the tip silently. A value that
does not parse as a point makes a version-2 file damaged (section 11, rule 4).

Informative: the callout is drawn as one polygon, the label (the rectangle of the background label) with a triangle
inserted. The triangle's base lies on the side of the label that the ray from the label centre to the tip crosses; its
centre is that crossing, moved so that the whole base lies on the side and keeps at least `0.25 x grad` from each
corner. The base is `grad` wide, at most half of the side's length minus the two corner margins. The triangle is
omitted (the polygon is the label) if the tip is inside the label or closer to it than `0.25 x grad`, or if the side
is too short for a base. The polygon is filled with the label colour (`s:hintergrund`). If that has alpha `00`, the
reference renderer draws the two legs of the triangle (base corner, tip, base corner) as a line in the text colour,
`max(1, 0.06 x grad)` wide with round ends and joins, so that the bubble still points. The presentation (section 5)
shows this as one `path`. Example: `testdata/format/callout`.

**Callout shapes.** With `s:form` the body of a callout is not the label but a shape around it, so that the text ink
(the label without its `0.25 x grad` padding) stays inside; the text itself does not move:

- `rounded`: the label with corners rounded by `0.75 x grad` (at most half the shorter side);
- `pill`: the label's height, corners rounded by half the shorter side (normally half the height), widened on both
  sides just enough that the ink's corners lie at least `0.1 x grad` inside the half circles;
- `ellipse`: the ellipse whose half axes are `sqrt(2)` times the ink's half width and half height plus the padding,
  centred on the label.

The triangle's base then lies on the outline of the body: centred where the ray from the body's centre to the tip
crosses it, `grad` long measured along the outline (at most an eighth of the outline's length), and the triangle
replaces the piece of outline between the two base points. The triangle is omitted if the tip lies inside the body or
closer to its outline than `0.25 x grad`; then the body alone is filled. Without `s:spitze` the attribute has no effect;
writers emit it only together with `s:spitze`, and a reader ignores it on a text without tip. Informative: the
presentation shows the outline as a polygon; Schnapp samples an elliptic body with at most 128 steps per quarter and
rounded corners with 13 points each, so very large bubbles have slightly coarser arcs. Example: `testdata/format/callout-shapes`.

**Thought bubble (`cloud`).** The body is a cloud and the tip is not a triangle but a trail of one to three circles
that get smaller towards the tip; the last circle is centred on the tip. The circles lie on the line from the point
where the ray from the body's centre to the tip last leaves the body, with equal gaps of at least `0.15 x grad`
between body and circles and between the circles, and keep at least half that gap from the whole outline; if three do not fit,
the larger ones (nearest the body) are dropped, and if the tip lies inside the body or not even one fits, there are no
circles and the body alone is drawn. With a label colour the body and the circles are filled with it; with alpha `00`
only the circles are drawn, as outlines in the text colour `max(1, 0.06 x grad)` wide. Example:
`testdata/format/callout-cloud`.

Informative: Schnapp builds the cloud from arcs whose centres lie on an ellipse around the ink (as for `ellipse`, with
the half axes kept between 0.3 and 1/0.8 of each other and grown in steps of 8 % until the polygon of the arc
centres contains the ink), one centre on each vertex and the same number per quarter spaced evenly along the ellipse,
about `2.2 x grad` apart (2 to 12 per quarter); each arc has 0.55 times the largest spacing as radius and runs between
the outer intersections with its neighbours. The circles of the tip have radii `0.45`, `0.3` and `0.18 x grad`, grown
up to twice that when the tip is far away (from `2.5 x grad`). The presentation shows the body as one polygon and the
circles as `circle` elements; readers ignore the presentation, so another writer may draw the cloud differently.

### 8.4 `"nummer"` step number

A filled circle with a number in it.

| Attribute | Value |
|---|---|
| `s:mitte` | point: centre of the circle |
| `s:wert` | integer, `0 <= wert <= max_number` |
| `s:radius` | circle radius, `0 < radius <= max_font_size` |
| `s:farbe` | fill colour of the circle |
| `s:rand` | OPTIONAL, format version 10 and later: outline around the circle (8.11) |
| `s:drehung` | OPTIONAL, format version 11 and later: rotation about `s:mitte`; the number turns with it (8.12) |

Informative: the number is drawn in bold white, centred, with font size `1.2 x radius`.

### 8.5 Layer attributes (all object types)

Every object is a layer above the image; stacking order is document order (section 8). Seven OPTIONAL attributes may
appear on the element of any object type:

| Attribute | Value |
|---|---|
| `s:name` | Name given by the user: at most 100 Unicode scalar values, no control characters (category Cc) and none of U+FFFE, U+FFFF. Missing or invalid: no name (the program shows one derived from type and content) |
| `s:ausgeblendet` | `true`: the layer is hidden. Any other value or missing: visible |
| `s:gesperrt` | `true`: the layer is locked against changes with the pointer. Any other value or missing: not locked |
| `s:deckkraft` | Layer opacity in percent, integer `0` to `100` (syntax of 5.2). Missing or invalid: `100` |
| `s:schatten` | Drop shadow, format version 2 and later: `ANGLE DISTANCE SOFTNESS COLOUR`, three numbers and a colour (5.2) separated by single spaces. Missing, invalid or in a version-1 file: no shadow (see below) |
| `s:gruppe` | Group, format version 2 and later: an integer `1` to `1073741824` (syntax of 5.2). Objects with the same value form one group. Missing, invalid or in a version-1 file: no group (see below) |
| `s:mischung` | Blend mode, format version 2 and later: `multiply` or `normal`. Missing, any other value or in a version-1 file: `normal` (see below) |

Writers emit them only when they differ from the default. The first four were added without changing the format
version (like the text attributes of 8.3): a reader that does not know them ignores them (section 11, rule 3) and shows
every object visible, unlocked and opaque. `s:schatten`, `s:gruppe` and `s:mischung` belong to format version 2 (below). No value of any of them
makes a file damaged.

A hidden layer is **kept** in the working file but drawn nowhere: not in the visible image, the exports, the
clipboard or the library preview. Hiding is not redaction; the content of a hidden object stays readable in `snAP`.
The layer opacity applies to the object as a whole (group opacity: overlapping parts of one object are not
compounded), in addition to the alpha of its colours.

Informative: for viewers of the `snAP` document the reference writer adds `display="none"` to a hidden object and
`opacity` (the percentage as a fraction) to a translucent one; the SVG export omits hidden objects and objects
with opacity 0, and writes `opacity`. Example: `testdata/format/layers`.

**Drop shadow (`s:schatten`).** `ANGLE` is the direction the light comes from, in degrees, 0 from the right and
counter-clockwise (readers reduce it to `0 <= angle < 360`); the shadow is the object's coverage moved by `DISTANCE`
away from the light, that is by `(−cos(angle)·d, +sin(angle)·d)` with y pointing down, blurred with a Gaussian of
standard deviation `SOFTNESS / 2` and filled with `COLOUR` (alpha included); it lies under the object, and the layer
opacity applies to object and shadow together. `0 <= DISTANCE <= 1000`, `0 <= SOFTNESS <= 200`, both in original pixels;
a value outside these, or a value that does not parse, means no shadow and does not make the file damaged. The attribute
belongs to format version 2: a writer emits `s:format="2"` if any object has it (section 12), and in a version-1 file it
is ignored. Informative: the reference renderer moves the coverage by whole pixels of the view and approximates the
Gaussian with three box filters; the SVG export and the presentation in a working file use a `filter` element
(`feGaussianBlur`, `feOffset`, `feFlood`, `feComposite`, `feMerge`) referenced from the object. Example:
`testdata/format/shadow`.

**Group (`s:gruppe`).** Objects carrying the same value belong together: a program selects, moves, hides and locks
them as one unit. Groups are flat (no nesting) and do not change drawing: stacking order, opacity, shadow and
visibility stay per object, and members need not be adjacent in document order. The value only identifies the group
within one file; it has no other meaning, and a writer MAY renumber groups. A group with a single member behaves like
an ungrouped object; a writer SHOULD omit the attribute on it (the reference writer does, so such a file stays version
`1` if nothing else needs version `2`). The attribute belongs to format version 2: a writer emits `s:format="2"` if any object has it
(section 12), and in a version-1 file it is ignored. Example: `testdata/format/groups`.

**Blend mode (`s:mischung`).** `multiply` blends the object as a whole (with its shadow and the layer opacity, like the
group opacity above) into what lies below by multiplying colour channels: with the object's pixel `Cs`, its coverage
`as` (alpha times layer opacity) and the backdrop `Cb` with alpha `ab`, the result is
`co = as·(1−ab)·Cs + as·ab·Cs·Cb + (1−as)·ab·Cb` and `ao = as + ab·(1−as)` (W3C Compositing, `multiply` with
source-over), computed on sRGB values like every blend in this format. On an opaque backdrop dark content stays dark and
white takes the object's colour — a highlighter. Writers emit the attribute only for `multiply`. It belongs to format
version 2: a writer emits `s:format="2"` if any object has it (section 12), and in a version-1 file it is ignored.
Informative: Schnapp's highlighter is an arrow without heads carrying `s:mischung="multiply"` (an arrow with heads and this
attribute is shown as a highlighter too; Schnapp writes `s:ende="none"` for it); the reference writer adds
`style="mix-blend-mode:multiply"` for viewers, in the working file and in the SVG export. Example:
`testdata/format/highlighter`.

### 8.6 Unknown object types

A reader that meets an unknown `s:typ` MUST NOT silently drop the object (that would lose data on the next save). It
treats the file as damaged and offers the visible image instead (section 11).

### 8.7 `"lupe"` magnifier (format version 2)

An enlarged copy of a part of the image, shown in a frame of its own with a line to where it comes from. The type
exists from format version 2 on: in a file with `s:format="1"` it is an unknown object type (8.6), and the file is
damaged.

| Attribute | Value |
|---|---|
| `s:quelle` | area (5.2): the source, the part of the original that is enlarged; `x0 < x1`, `y0 < y1` |
| `s:ziel` | area: the target, where the enlarged copy is shown; `x0 < x1`, `y0 < y1` |
| `s:strich` | stroke of both frames and of the connecting line |
| `s:strichart` | OPTIONAL: line style of both frames and of the connecting line (8.8) |
| `s:form` | OPTIONAL: shape of both areas, `rounded` or `ellipse` (see below). Missing or any other value: a rectangle. Writers emit it only for `rounded` and `ellipse` |

Width and height of both areas MUST be greater than 0 and at most `max_size`. The magnification is not stored: it is
`target width / source width` horizontally and `target height / source height` vertically, with the source measured
**in the view** (section 7, see below). Schnapp keeps both equal; a file in which they differ is valid and is drawn
stretched.

**The content is not stored, and it is the view that is magnified.** Both areas are stored in pixels of the original,
like all objects, but the target shows the source as the view shows it, read anew from the original (`snAO`) whenever
the object is drawn. A redaction in the source therefore shows in the magnifier at once, and no part of the file keeps a
copy of the redacted content (section 9). The source is mapped into the view per axis without clamping to the crop
(`view(v) = v - crop.min - removed`, where `removed` counts the squeezed-away pixels before `v` inside the crop, and a
point inside a strip falls on its edge): strips squeezed away inside the source drop out, so the target has no empty
band for them, and what lies before or after the crop keeps its width. Only what the view shows is magnified: a target
pixel whose view pixel lies outside the view (outside the crop or the original) or whose centre lies in the transparent
gap of a seam (7.2) stays transparent, so that a magnifier never carries anything cropped or squeezed away, nor
anything the gap hides, into an export. Annotations under the source are not part of the content. The `snAP` document
carries the frames and the line as presentation, never pixels.

Drawing, bottom to top, all in the colour and width of `s:strich`:

1. the connecting line between the centres of source and target, cut off where it enters either area (from the edge of
   the source to the edge of the target), with round caps; no line if the areas overlap;
2. the frame around the source;
3. the enlarged content in the target, by **nearest neighbour** without smoothing: with `qa` the source in the view
   (both corners mapped as above), the target pixel whose centre is at `z` (original pixels) shows the view pixel
   `floor(qa.min + (z - ziel.min) x qa.size / ziel.size)`, per axis, and that is the original pixel the view shows
   there; if `qa` has no extent on an axis (the source lies inside a strip), the target stays transparent;
4. the frame around the target.

**Shape.** With `s:form="ellipse"` each area is the ellipse inscribed in it; with `s:form="rounded"` each area is a
rectangle whose corners are rounded with the radius `0.2 x` its shorter side (no rounding below half a pixel, as for the
corner radius of a `kasten`, 8.2). Each frame is then drawn like the stroke of a `kasten` of that shape without fill
(8.2: `s:form` resp. `s:eckradius`, line style 8.8). In step 3 a target pixel shows its content only if its centre lies
inside the shape of the target; the others stay transparent. The connecting line in step 1 runs on the same line
between the centres and is cut off where it leaves the shape of the source and where it enters the shape of the target
(still no line if the two rectangles overlap). The shape does not change the format version: the magnifier itself is
version 2, and a reader that knows the magnifier but not `s:form` draws it as a rectangle. Example:
`testdata/format/magnifier-shapes`.

Without crop offset and strips the view is the original, and step 3 reads
`floor(quelle.min + (z - ziel.min) x quelle.size / ziel.size)`. Each frame is centred on the edge of its area and has
square outer corners, like a `kasten` with corner radius 0 (without `s:form`). The layer attributes (8.5) apply to the object as a whole.
Example: `testdata/format/magnifier`.

Informative: the SVG export embeds, inside a nested `svg` element at the target that clips to it
(`preserveAspectRatio="none"`, `image-rendering:pixelated`), the smaller of two PNG images, both with the hidden pixels
transparent: the whole view pixels under `qa`, limited to the view, with `qa` as `viewBox`; or, if it has fewer pixels
(magnification below 1), the finished content on the pixel grid of the original inside the target and the crop, with
the target as `viewBox`. With `s:form`, the nested `svg` element lies in a group clipped to the shape of the
target (`clipPath`); the viewer smooths that edge, Schnapp's renderer does not (the frame covers it). A magnifier whose target lies in no visible tile carries no image. Since the export embeds up
to the source area, Schnapp counts that area in its rendering budget. An image that an earlier magnifier already
embedded (the same view pixels, or the same finished content) is written once with an `id` and repeated with a `use`
element. Schnapp refuses an SVG export whose magnifier images (each distinct image once) would hold more than four
times the pixels of the view, unless told to ignore its limits.

### 8.8 Line style (`s:strichart`, format version 2)

Arrow (8.1), box (8.2) and magnifier (8.7) MAY carry `s:strichart`: `dashed` or `dotted`. Missing or any other value:
`solid`; writers omit it for `solid`. A writer emits `s:format="2"` if any object has it (section 12); in a file with
`s:format="1"` it is unknown content (section 11, rule 3) and is ignored. The heads of an arrow and the legs of a callout
are always solid.

Informative (w = stroke width, original pixels): `dashed` has dashes `3w + 2` long with gaps of `2w + 2` and square
(butt) ends; `dotted` has discs of diameter w, `2w + 2` apart from centre to centre. The number of dashes or dots is
rounded and all lengths are scaled by the same factor, so that the pattern fits:

* an open line (the arrow's line between its heads, the magnifier's connecting line) starts and ends with a whole dash or
  a dot; a line shorter than one dash is solid, a dotted line shorter than w is one dot in its middle;
* an outline (box, magnifier frames) is fitted side by side, from corner to corner, with half a dash or a dot on each
  corner, so that every corner is covered; for rounded corners the sections run from the middle of one corner arc to the
  middle of the next.

On a square outline the horizontal dashes include the corners (like the solid stroke). Where an arrow has a head, the
line's last dash ends under the head; a dotted line has, instead of its last dot, the half disc behind the head.
Informative: the reference renderer draws a stroke solid when its pattern would have more than 16384 pieces (estimated
per stroke — the arrow's line, a box outline, each magnifier frame and its line — as length ÷ (dash + gap) + 1, per side
for square outlines); the SVG export draws the
pieces explicitly (dashes as one path, dots as circles), not with `stroke-dasharray`; the presentation in a working file
only approximates the pattern with `stroke-dasharray` on the solid shape (magnifier frames solid), which keeps `snAP`
small — readers use `s:strichart` alone.

### 8.9 `"freihand"` freehand stroke (format version 3)

A freehand stroke is an open polyline in original pixels.

| Attribute | Value |
|---|---|
| `s:punkte` | REQUIRED. 2 to 4096 entries `x,y` (point syntax, 5.2), separated by single spaces, in drawing order: the first is the first point, every further one the offset from its predecessor. A reader adds the offsets and rounds every resulting point to 1/100 pixel; writers SHOULD write offsets in whole hundredths. Not all points equal |
| `s:strich` | REQUIRED. Stroke colour and width as for the arrow (8.1) |
| `s:strichart` | OPTIONAL, as in 8.8 (the pattern runs along the whole polyline, a whole dash or a dot at both ends) |
| `s:rand` | OPTIONAL, format version 10 and later: outline around the stroke (8.11); ignored with `s:flaeche` |
| `s:flaeche` | OPTIONAL, format version 12 and later: `"true"` makes the polyline a closed area (see below); any other value makes the file damaged |

The stroke has round ends and round joins and is drawn so that every pixel is covered once, also where the line
crosses itself or turns back (a translucent colour does not get darker there). Layer attributes (8.5) apply, including
`s:mischung` (Schnapp's free highlighter). The object type exists from format version 3 on: in a file with
`s:format="1"` or `"2"` it is an unknown object type (8.6), and the file is damaged; a writer emits `s:format="3"` if the
document contains one (section 12). Fewer than 2 or more than 4096 points, an entry that does not parse, a sum that is not finite or outside `max_coordinate` (section 10), or a polyline of zero length
(all points equal after rounding) make the file damaged. Informative: Schnapp smooths and thins a stroke when the pointer is released and stores the result; the points
are not control points of a curve. The presentation is a `path` with the same numbers: `M` with the first point, then
`l` with the offsets. Example:
`testdata/format/freehand`.

**Area** (`s:flaeche="true"`, format version 12): the points are a closed polygon (the last joined to the first), at
least 3 of them, filled with the colour of `s:strich` by the non-zero winding rule; there is no stroke, the width of
`s:strich`, `s:strichart` and `s:rand` have no effect, and `s:mischung="multiply"` or fewer than 3 points make the file
damaged.
Informative: Schnapp writes it when an area drawn with the lasso is erased as a cover; the presentation is a closed
`path` with `fill` and `fill-rule="nonzero"`. The attribute exists from format version 12 on: in a file with
`s:format` below `"12"` it is unknown content and is ignored (section 11), and the points are an open stroke.
Example: `testdata/format/freehand-area`.

### 8.10 `"stempel"` stamp (format version 4)

A stamp is a named symbol in an area, optionally on a badge.

| Attribute | Value |
|---|---|
| `s:zeichen` | REQUIRED. Name of the symbol, 1 to `max_stamp_name_bytes` characters from `a`–`z`, `0`–`9` and `-` (`s:name` is the layer name, 8.5): `check`, `cross`, `warning`, `info`, `question`, `exclamation`, `star`, `plus`, `minus`, `heart`, `idea`, `flag`. Any other name is kept as written and drawn as `question`; it does not make the file damaged, so later versions may add symbols |
| `s:bereich` | REQUIRED. Area as for the box (8.2), each side at least `min_stamp_side` pixels |
| `s:farbe` | REQUIRED. Colour of the symbol |
| `s:grund` | REQUIRED. Colour of the badge; alpha `00` means no badge |
| `s:drehung` | OPTIONAL, format version 11 and later: rotation about the centre of `s:bereich` (8.12) |

The symbol and the badge fill the area. With a badge, the badge is the ellipse inscribed in the area (for `warning` a
triangle with its apex at the top) in `s:grund`, and the symbol stands on it at 60 % of the area's size around its
centre (for `warning` at full size, inside the triangle); without a badge the symbol fills the area (for `warning`
with the triangle as an outline). The symbol is the union of its polygons: where they overlap, a translucent colour
covers once. Informative: Schnapp's symbols are its own filled polygons on a 24 × 24 grid, a round badge has at most
64 steps per quarter; the presentation is a `g` with the badge (an `ellipse`, for `warning` a `path`) and one `path`
holding all polygons of the symbol (default fill rule, equal orientation), points rounded to 1/100 pixel. Layer attributes (8.5) apply. The object
type exists from format version 4 on: in a file with `s:format` below `"4"` it is an unknown object type (8.6), and the
file is damaged; a writer emits `s:format="4"` if the document contains one (section 12). Example:
`testdata/format/stamps`.

### 8.11 Outline (`s:rand`, format version 10)

An outline surrounds the whole shape of an arrow (also without heads), a freehand stroke, a text label (with `s:spitze`
the body with its tip, for a thought bubble also the circles) or a step number. It is drawn below the object, inside
the same layer: layer opacity, shadow and blending (8.5) apply to outline and object together.

| Attribute | Value |
|---|---|
| `s:rand` | OPTIONAL. `#rrggbbaa` (colour, 5.2) or `#rrggbbaa WIDTH`: colour, then a single space and a number `WIDTH >= 0.01` in original pixels. Without a width the width is automatic (below). Writers emit it only with alpha above `00` |

The shape is what the object fills: the line with its heads (a dashed or dotted line: each dash and dot, the gaps stay
open), the stroke of a freehand line, the label rectangle (with `s:spitze` the body and the triangle of the tip, for a
thought bubble also its circles; with `s:spitze` but too close for a triangle only the body), the circle of a step
number. The outline is that shape grown by the width on all sides with round corners (the Minkowski sum with a disc),
filled in the outline colour as one area: where parts overlap, a translucent colour covers once. A text without label
colour (alpha `00`) shows the outline as a ring centred on the outline of the empty label, as wide as the outline,
instead of a filled area. Hit testing and handles stay at the shape without outline.

The automatic width is the stroke width divided by 3 for arrow and freehand stroke, `grad / 12` for a text and the
diameter divided by 16 for a step number, each rounded to whole pixels and at least 1. A reader limits a given width
to `16 x f` with `f = max(1, floor(min(width, height) / 1080))` of the original (the factor of the seam edge, 7.1); an `s:rand` that
does not parse is ignored (no outline). On a highlighter (an arrow or freehand stroke with `s:mischung="multiply"`,
8.5) and on other object types it has no effect.

The attribute exists from format version 10 on: in a file with `s:format` below `"10"` it is unknown content and is
ignored (section 11, rule 3), so the outline is missing but nothing else changes; a writer emits `s:format="10"` if
any object carries one (section 12). Informative: the presentation puts, before the object's own elements, a `g` in
the outline colour (its alpha as `opacity`) holding the grown shape: areas filled and stroked with twice the width
(`stroke-linejoin="round"`), lines stroked with the line width plus twice the outline width. Example:
`testdata/format/border`.

### 8.12 Rotation (`s:drehung`, format version 11)

A box (not a spotlight), a text (also a callout and a text field), a step number and a stamp may be rotated.

| Attribute | Value |
|---|---|
| `s:drehung` | OPTIONAL. Number of degrees, clockwise on screen (y pointing down, as SVG `rotate`), with `-180 < value <= 180`. Missing: `0`. Writers emit it only when it is not `0`, rounded to 1/100 degree |

The object is described unrotated by its other attributes and then turned as a whole about its centre: for box and
stamp the centre of `s:bereich`, for a step number `s:mitte`, for a text the centre of its label rectangle (the text
block with its padding, 8.3, independent of `s:form`; for a text field the label spans the fixed width). Like the label
itself, the centre of a text follows the measured font; a reader with other font data turns about a slightly
different point. Everything
the object draws turns with it: outline and line style (8.8), corners, fill, the lines of text and their decorations,
the body of a callout, the number of a step number, badge and symbol of a stamp, and the outline of 8.11. The tip of
a callout (`s:spitze`) is a point in original pixels and does not turn; the triangle (or the circles of a thought
bubble) is laid out on the unrotated body towards the tip turned back into the unrotated frame, and then turned with
the body, so it still points at `s:spitze`. A layer shadow (8.5) is not turned: it falls in the image's direction.

A value that is not a number, not finite or outside `-180 < value <= 180` makes the file damaged; a valid value with
more than two decimals is rounded to 1/100 degree. On a box with `s:aussen="true"` the attribute has no effect. Arrows,
highlighters, freehand strokes and polygons have no angle: they are rotated by rotating their points.

The attribute exists from format version 11 on: in a file with `s:format` below `"11"` it is unknown content and is
ignored (section 11, rule 3); a writer emits `s:format="11"` if any object carries one (section 12), so that an older
reader reports the file as newer instead of showing the object unrotated. Informative: the presentation keeps the data
on the object element and draws the unrotated object inside a child `g` with `transform="rotate(W CX CY)"` (a rotated
box becomes a `g` holding that group); a text stays a `text` element. Example: `testdata/format/rotation`.

### 8.13 `"vieleck"` polygon (format version 13)

A polygon is a closed shape of corners in original pixels, with a fill and a stroke.

| Attribute | Value |
|---|---|
| `s:ecken` | REQUIRED. 3 to 1024 corners `x,y`, written like `s:punkte` of the freehand stroke (8.9): the first corner absolute, every further one the offset from its predecessor; a reader adds the offsets and rounds every corner to 1/100 pixel. The last corner is joined to the first. After rounding, at least 3 corners differ and not all of them lie on one straight line |
| `s:strich` | REQUIRED. Stroke colour and width as for the arrow (8.1); width `0` or a transparent colour: no stroke |
| `s:strichart` | OPTIONAL, as in 8.8 (the pattern runs side by side from corner to corner, with half a dash or a dot at every corner, like the square box) |
| `s:fuellung` | REQUIRED. Fill colour `#RRGGBBAA` (5.2); alpha `00`: no fill |

The fill covers the inside by the non-zero winding rule (the sides may cross). The stroke is centred on the sides and
has mitred corners; where the mitre would reach more than 4 times half the stroke width beyond the corner (the SVG
`stroke-miterlimit` default), the corner is bevelled. Every pixel of the stroke is covered once, except where a side
turns back on itself (a 180° turn) or two sides overlap: there the edge smoothing of both counts. Layer attributes (8.5)
apply; a polygon has no `s:rand` (8.11) and no `s:drehung` (8.12): it is rotated by rotating its corners.

The object type exists from format version 13 on: in a file with `s:format` below `"13"` it is an unknown object type
(8.6), and the file is damaged; a writer emits `s:format="13"` if the document contains one (section 12). Fewer than 3
or more than 1024 corners, an entry that does not parse, a sum that is not finite or outside `max_coordinate` (section
10), or corners that after rounding are fewer than 3 different points or all lie on one straight line (for example
`A, B, A, B`) make the file damaged. The corners of all polygons count
towards `max_freehand_total` (section 10). Informative: the presentation is a `path` with the same numbers as
`s:ecken` (`M`, then `l` with the offsets, closed with `Z`), `fill-rule="nonzero"`, `stroke-linejoin="miter"` and
`stroke-miterlimit="4"`. Example: `testdata/format/polygon`.

## 9. Redaction

Redacting (blacking out, pixelating or blurring) is **not** an object. It overwrites pixels of the original, and the
result is what `snAO` holds; the visible image is derived from the same pixels. After a redaction no part of the file,
neither the visible image, `snAO` nor `snAP`, contains the original pixels, and no undo information is stored. After
blacking out or pixelating nothing of the covered content remains; a blur is a deliberate exception: it keeps a
softened trace, and blurred text can sometimes be guessed back by comparing candidates. Use it for appearance, not
for secrets.

Consequences for implementations:

* A writer MUST write redacted pixels, never a layer that merely hides them.
* A pixelation SHOULD NOT be invertible from what remains. Block means, even with random noise added per block, can
  be computed back for small and medium text. The reference editor therefore fills every block with the mean of the
  *whole* redacted area, shifted by a random offset per block (the same offset for R, G and B), so that no block
  carries information about the pixels it covers. The example `redaction` uses plain block means so that it can be
  generated reproducibly, and is not a model for a real redaction.
* A blur SHOULD use only pixels inside the blurred area and SHOULD NOT mix pixels across the edge of a squeeze strip
  (section 7), so that nothing squeezed away bleeds into the visible image. The reference editor blurs each piece
  between strip edges separately.
* A reader has nothing to interpret: a redaction is indistinguishable from ordinary pixels. Programs MUST NOT try to
  reconstruct covered content.

Crop and squeeze are the opposite: they are non-destructive. The uncropped original, including everything cropped or
squeezed away, stays in `snAO`. **Whoever passes a working file on passes the whole original with it.** Schnapp's
exports (flat PNG/JPG, SVG) contain only the visible part.

## 10. Limits and constants

Readers MUST reject a file that exceeds a limit and SHOULD reject it before allocating memory for the excess (no
allocation of an announced size in advance; memory grows with the bytes actually read). Writers MUST stay within the
limits. The table is machine-checked against the implementation by `TestFormatSpezifikationKonstanten`; a change to a
value here and to the code must happen in the same commit.

| Key | Value | Meaning |
|---|---|---|
| `format_version` | 15 | highest value of `s:format` read and written by this version (`15` only with an `s:titel`, `s:copyright` or `s:beschreibung`, section 6; `14` only with an `s:skala` with decimals, 7.5; `13` only with a `vieleck`, 8.13; `12` only with an `s:flaeche`, 8.9; `11` only with an `s:drehung`, 8.12; `10` only with an `s:rand`, 8.11; `9` only with a text with `s:umbruch` greater than `0`, 8.3; `8` only with an `s:rahmen`, `s:ecken` or `s:bildschatten`, 7.6; `7` only with an `s:skala`, 7.5; `6` only with a crop beyond the original, 7.4, or an `s:leinwand`; `5` only with a box with `s:aussen`, 8.2; `4` only with a `stempel`, 8.10; `3` only with a `freihand`, 8.9; `2` only with a `lupe`, an `s:spitze`, an arrow head other than the defaults, an `s:strichart`, an `s:form`, an `s:schatten`, an `s:gruppe` or an `s:mischung`, section 12) |
| `namespace` | `urn:x-schnapp:1` | Schnapp XML namespace |
| `chunk_svg` | `snAP` | chunk with the compressed SVG |
| `chunk_orig` | `snAO` | chunk with the original PNG |
| `original_ref` | `schnapp:original` | `href` of the `image` element |
| `max_side` | 32768 | largest width or height of the original (2^15) |
| `max_pixels` | 268435456 | largest area of the original (2^28; 1 GiB as 8-bit RGBA) |
| `max_file_bytes` | 1073741824 | largest file (1 GiB) |
| `max_chunk_bytes` | 536870912 | largest single chunk (512 MiB) |
| `max_svg_bytes` | 67108864 | largest decompressed SVG (64 MiB) |
| `max_svg_elements` | 200000 | most XML elements |
| `max_svg_depth` | 64 | deepest element nesting |
| `max_objects` | 10000 | most objects |
| `max_text_chars` | 10000 | most characters in one text object |
| `max_stripes` | 1024 | most squeeze strips |
| `max_tiles` | 4096 | most tiles: (row strips + 1) x (column strips + 1) |
| `max_coordinate` | 1000000 | largest absolute value of a coordinate |
| `max_size` | 100000 | largest width, radius or corner radius |
| `max_font_size` | 4096 | largest `s:grad` and `s:radius` |
| `max_number` | 1000000 | largest `s:wert` |
| `max_freehand_points` | 4096 | most points of one `freihand` (8.9) |
| `max_polygon_corners` | 1024 | most corners of one `vieleck` (8.13) |
| `max_freehand_total` | 1048576 | most points of all `freihand` objects and corners of all `vieleck` objects of one file; a reader MUST count them before allocating the list of a stroke |
| `min_stamp_side` | 4 | smallest width and height of a `stempel` area (8.10) |
| `max_stamp_name_bytes` | 64 | longest `s:zeichen` (8.10) |
| `min_scale` | 10 | smallest `s:skala` in percent (7.5) |
| `max_scale` | 400 | largest `s:skala` in percent (7.5) |
| `max_border` | 500 | widest `s:rahmen` in view pixels (7.6) |
| `max_corner_radius` | 4000 | largest `s:ecken` in view pixels (7.6) |

Original width and height are at least 1.

## 11. Reader rules

1. **Verify the container**: signature, chunk lengths and CRCs. Reject on any mismatch (damaged).
2. **Version.** Read `s:format` first. A version greater than the highest one the reader supports MUST be rejected as
   "newer"; the reader MUST NOT interpret such a file (the layout may differ in any respect) and SHOULD offer the
   visible image as a plain picture; it MUST NOT save over the file, or the newer layers would be lost. A version
   that is missing, not an integer, or less than 1 is damaged. Older supported versions MUST be read. The version is
   decided before any other content is judged, so a newer file that also contains an object type unknown to the
   reader is reported as newer, not as damaged. Within a supported version, only the object types of that version
   exist: a `lupe` (8.7) in a file of version 1, a `freihand` (8.9) in a file of version 1 or 2, or a `stempel` (8.10) in a file of version 1 to 3, is an unknown object type, and the file is damaged.
3. **Unknown content.** Attributes or elements that are not defined here and are not an object (`s:typ`) MUST be
   ignored, whatever their namespace; so are the presentation elements and attributes. Position matters for two elements: `s:streifen` counts only as a direct child of `s:ansicht`, and `s:schlagwort` only as a direct child of `s:meta`; anywhere else they are unknown content and have no effect (they are neither data nor damage). Readers MUST NOT accept them elsewhere, so that all readers see the same strips and keywords. Unknown *object types* are not
   ignored (8.6). Unknown content is not preserved when the reader saves the file.
4. **Strictness.** A required attribute that is missing, a value that does not parse, a value outside the ranges of
   sections 7, 8 and 10 (except the presentation attributes `s:kante`, whose unknown values mean `zigzag`, `s:leinwand`, `s:skala`, `s:rahmen`, `s:ecken` and `s:bildschatten`, 7.1), a rectangle outside the original,
   overlapping strips, a view that would be empty, an `s:ansicht` that is missing, or an original whose size differs from the root's `width`/`height` makes
   the file **damaged**. A reader MUST apply the same validation whether it loads pixels or only reads metadata.
5. **Safety.** Parse XML strictly. Do not resolve external or internal entities (only the five predefined entities
   and character references occur), do not fetch anything, do not follow `href`. Enforce the limits of section 10
   while reading, including the element count and depth.
6. **Damaged or newer file**: still open the visible image as a plain picture, and do not write back to the file.
7. **Metadata only** (library index): a reader MAY read only `snAP`, `IHDR` and the head of `snAO` without decoding any
   pixels, with the same decisions as above.

## 12. Writer rules

1. Write the chunks of section 2 and the document of section 5; use the formats of section 5.2 (lower-case colours,
   points without spaces, any decimal number form that round-trips; the reference writer uses Go's shortest `%g`
   form, e.g. `1e+06`).
2. Emit `s:format`, `viewBox`, the `image` placeholder, `s:ansicht` with `s:zuschnitt` (and `s:kante`, which a writer SHOULD emit, 7.1), and the object
   layer even when there is nothing in them.
3. Write redacted pixels (section 9).
4. Do not add anything that identifies the machine or user (section 13).
5. Write objects in stacking order, bottom first.
6. A program that stores a changed view of the file SHOULD rewrite all of it (visible image, `snAP`, `snAO`) rather
   than patch single chunks.
7. Write the lowest format version that carries the content: `s:format="15"` if and only if `s:meta` carries
   `s:titel`, `s:copyright` or `s:beschreibung` (section 6); otherwise `s:format="14"` if and only if `s:skala` has decimals
   (7.5); otherwise `s:format="13"` if and only if the document contains a
   `vieleck` (8.13); otherwise `s:format="12"` if and only if a `freihand` carries
   `s:flaeche="true"` (8.9); otherwise `s:format="11"` if and only if an object carries
   `s:drehung` other than `0` (8.12); otherwise `s:format="10"` if and only if an object carries
   `s:rand` (8.11); otherwise `s:format="9"` if and only if a text has `s:umbruch`
   greater than `0` (8.3); otherwise `s:format="8"` if and only if `s:ansicht` carries
   `s:rahmen`, `s:ecken` or `s:bildschatten` (7.6); otherwise `s:format="7"` if and only if it carries
   `s:skala` (7.5); otherwise `s:format="6"` if and only if the crop reaches beyond
   the original (7.4) or `s:ansicht` carries `s:leinwand`; otherwise `s:format="5"` if and only if the document contains a
   box with `s:aussen="true"` (8.2); otherwise `s:format="4"` if and only if it contains a `stempel` (8.10); otherwise `s:format="3"` if and only if it contains a `freihand` (8.9); otherwise
   `s:format="2"` if and only if the document contains a
   `lupe` (8.7), a text with `s:spitze` (8.3), an arrow with `s:ende` or `s:anfang` (8.1), a box with `s:form` (8.2) or
   an object with `s:strichart` (8.8), `s:schatten`, `s:gruppe` or `s:mischung` (8.5), otherwise `1`. A reader that knows only version 1 then still reads
   every file without them, and reports a file with one as newer instead of damaged.

## 13. What is not stored

* No file-system paths, no user, host or domain names, no program or version names of the writer, no time stamps other
  than the optional `s:erstellt`, no GPS or device data. The namespace string and the chunk names identify the
  format, not a person or machine.
* No `tEXt`/`iTXt`/`zTXt`/`eXIf`/`tIME` chunks.
* `s:autor` is written only if the user set an author; `s:quelle` names the application whose window was captured
  and only when known.
* No history: undo information, the rescue copy (a separate file in the user's state directory) and the object
  identifiers are not part of the file.
* Exports are different files: a flat PNG or JPG carries only pixels (unless the user asks to include the title, author,
  copyright, description and keywords; then they are written in the usual form of the format and nothing else), and the SVG export contains no `s:` attributes
  and no namespace of Schnapp at all.

### 13.1 Annotations on the clipboard (informative)

Copied annotations (ADR-0045) travel under the MIME type `application/x-schnapp-objects`: an SVG document exactly like
the `snAP` document (section 5, with the view of section 7 and the objects of section 8) — same namespace, `s:format`, size, `s:ansicht` with crop, strips and edge style
of the source screenshot — that contains only the copied objects in stacking order and no metadata (`s:meta` is
present but empty apart from `s:bearbeitet`). It carries no pixels; the `image` element is the usual placeholder. A
reader applies the limits of section 10 and the rules of section 11 as for a working file; the format version rule
(section 12, rule 7) is the same. A PNG of the annotations on a transparent background is offered alongside under `image/png`.

## 14. Examples and conformance

The directory [`testdata/format/`](../testdata/format/) contains synthetic examples (64 x 48 pixels, `minimal` 32 x 24; generated, no real
screenshots). For each there is the working file `NAME.png` and the decompressed `snAP` document `NAME.snap.svg`:

| Name | Shows |
|---|---|
| `minimal` | smallest valid file: no objects, no metadata, whole image visible |
| `objects` | one object of each type, full metadata with keywords |
| `view` | crop plus one row strip and one column strip, one box, edge style `wave` |
| `no-edge-style` | like `minimal`, but `s:ansicht` has no `s:kante` (a valid version-1 file written before the attribute existed; readers use `zigzag`) |
| `redaction` | one filled and one pixelated redaction, applied to the pixels |
| `text-style` | one text with all optional text attributes: a family that is not installed, `bold italic underline strike`, `center` |
| `layers` | three objects with layer attributes: a named, half-opaque box, a hidden and locked arrow, a step number without them |
| `arrow-heads` | format version 2: four arrows: `open` head at `B`, `dot` at `A` only on a curve, `diamond` at `A` and `notched` at `B`, and a curved line without heads |
| `line-styles` | format version 2: a `dashed` arrow with the default head, a curved `dotted` line, a `dotted` square box and a `dashed` box with rounded corners |
| `ellipse` | format version 2: a filled ellipse with a solid outline and a circle with a `dashed` outline |
| `groups` | format version 2: a box and an arrow forming one group (`s:gruppe="1"`) and a step number without group |
| `freehand` | format version 3: a red freehand stroke with a curve and a sharp turn, and a free highlighter with `s:mischung="multiply"` |
| `highlighter` | format version 2: a yellow arrow without heads blended with `s:mischung="multiply"` (a highlighter) |
| `shadow` | format version 2: a filled box with a soft black shadow at 40 % opacity down and to the right and an arrow with a sharp blue shadow 3 pixels to the right (light from the left, angle 180) |
| `callout` | format version 2: two texts with `s:spitze`, one with a label (filled polygon) and one without (legs as a line) |
| `callout-shapes` | format version 2: a white callout of shape `pill` and a yellow one of shape `ellipse` (`s:form`, 8.3) |
| `callout-cloud` | format version 2: a white thought bubble (`s:form="cloud"`, 8.3) with three circles towards its tip, and one without label colour (only the circles' outlines) |
| `stamps` | format version 4: a `check` on a green badge, a `warning` on a yellow triangle and a blue `star` without badge (8.10) |
| `spotlight` | format version 5: two spotlights (`s:aussen="true"`, 8.2): a rounded one darkening with black at 50 % and an elliptic one at 30 % with a white outline |
| `canvas` | format version 6: the crop reaches beyond the original on all sides (7.4), margin colour white, a box reaching into the margin |
| `scale` | format version 7: output scale 50 % (`s:skala`, 7.5), the visible image is 32 x 24 pixels; one box |
| `properties` | format version 15: title, author, copyright and a description with a line break in `s:meta` (section 6), keywords; no objects |
| `scale-exact` | format version 14: output scale 62.5 % (`s:skala` with a decimal, 7.5) for an output 40 pixels wide, the visible image is 40 x 30 pixels; one box |
| `border` | format version 10: a curved arrow with a white outline of automatic width, a dashed line with a translucent black outline 3 pixels wide, a text label with a yellow outline and a step number with a dark outline (`s:rand`, 8.11) |
| `polygon` | format version 13: a red polygon with a translucent blue fill and a sharp corner that is bevelled, and a dotted outline without fill (`vieleck`, 8.13) |
| `freehand-area` | format version 12: a white closed area drawn as a lasso cover (`s:flaeche="true"`, 8.9) over a blue freehand stroke |
| `rotation` | format version 11: a box rotated by 30 degrees, an ellipse by -45, a text label by 90 with a callout tip that stays in place, a step number by 15 and a stamp by -120 (`s:drehung`, 8.12) |
| `text-wrap` | format version 9: a text field 120 pixels wide (`s:umbruch`, 8.3) whose sentence wraps into several lines, centred in the field, on a label spanning the whole width |
| `effects` | format version 8: a dark border 3 pixels wide, corner radius 8 and a soft shadow down and to the right (7.6); the visible image has the effect size (84 x 68 pixels) with the view at its offset, without the effects themselves; one box |
| `magnifier` | format version 2: one magnifier with a non-integer source over a column strip (the strip drops out of the magnified view, 8.7); the visible image shows no annotations, as in all examples |
| `magnifier-shapes` | format version 2: an elliptic magnifier and a rounded one with a dashed line style (`s:form`, 8.7) |

In the examples the visible image is the view *without* annotations (annotation rendering depends on a font
rasteriser and is not part of the format).

`go test ./internal/fileformat` checks that

* the writer reproduces every example byte for byte (`-update` rewrites them after an intended change);
* the reader reads every example with the expected content, and rejects the damaged variants of section 11;
* the constants of section 10 and the format version equal those of the code, and every `s:` item the writer emits is
  described in this document.

An implementation is conformant if it reads all examples with the same result and, as a writer, produces files that
the reference reader accepts and that follow sections 2 to 9.
