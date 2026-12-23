<div align="center" width="100%">

<a href="https://github.com/gravitton">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/gravitton.github.io/refs/heads/main/docs/images/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/gravitton.github.io/refs/heads/main/docs/images/logo-light.svg">
  <img alt="Gravitton blog" src="https://raw.githubusercontent.com/gravitton/gravitton.github.io/refs/heads/main/docs/images/logo-light.svg" width="300">
</picture>
</a>

[![Build Status][ico-workflow]][link-workflow]
[![Website][ico-website]][link-website]

Posts on the decisions behind the packages and the engine

<hr>

</div>

The source of [the blog][link-website], built with [Hugo][link-hugo] and deployed by GitHub Pages.

## Writing

```shell
hugo server
```

A post is a folder `content/posts/<number>-<slug>`, numbered in the order it was planned: the text in `index.md`, its
images beside it, and its code in `code/`. The front matter gives the `slug`, which keeps the number out of the URL,
and `keywords`, which go into the page's metadata. A post stays out of the published site while its front matter
says `draft: true` or its date is still to come; `hugo server` shows it anyway, through
`config/development/hugo.toml`, marked as a draft.

`repository` in the front matter names the library a post is about, or a list of them, by the name of its
repository. The page links each to `/libraries/<name>/`, which lists the posts about that library, and the home
page offers the same pages as a filter.

Every post carries `lastmod` in its front matter: its own date until it is changed after it went out, then the
day of the change, which the page shows beside the date as "updated" and the metadata carries as the modified
time.

### Series

`series` in the front matter names the series a post belongs to, one of `params.series` in `hugo.toml`, and a post
without it is in none. Its number in the series is its place by date among the posts of that series published so far,
so it is written nowhere: a post shows it as "Engine series, part 1", the lists as "Engine 1". Each series has a page at
`/series/<name>/`, which lists its posts from the first. The number of the folder counts the posts of the whole
blog and is not shown.

### Games

A post about a game opens with it, playable in the page:

```markdown
{{</* game example="tutorial/08-snake" title="Snake" poster="play.png" caption="Optional, Markdown allowed" */>}}
```

`example` is the path of the example on the site of the engine and `poster` a picture beside the post. The game is
loaded when the poster is clicked, never before; without JavaScript the poster links to its page.

### Figures

A figure lives where its reader is and is written by the generator of that repository, never by hand.

- **A figure of a package** is in that package's README, beside the snippet whose values it draws. A package gets
  no figure that only a post needs.
- **A figure of a post** shows the post's own example: its shapes, its map, its numbers. It is drawn by
  `generator`, the generator the packages share, from the answers of the libraries or from the arithmetic and the
  compiler costs the post's code checks. Every number it draws must be quoted in its post, or the generator stops
  and names it.
- **A copy of a package's figure** is the exception, for a post whose snippet is the README's own, so the picture
  still draws the code above it. It is listed in `generator/copies.go` and copied from the module at the tag the
  generator's `go.mod` requires, never from a checkout.

A figure of a post draws at the sizes of the package it shows, so a post's own figure and a copy beside it read at
one scale: geometry's 20 px a unit, the small, medium and large cells of hexagon and of grid, and spatial's 2.25 px
a unit. A figure that cannot fit is cut down to fit, a window of its map or one panel instead of two, never drawn
at a smaller cell.

`go run .` in `generator` writes every figure of both kinds as `<figure>-light.svg` and `<figure>-dark.svg` into
the folder of its post, and a post names the light one. CI deletes every figure, runs the generator on the tags
alone and fails on any difference, so a stale, a missing and a leftover figure all fail, and so does a figure whose
post was renamed.

### Links between posts

A post links back to an earlier one with a relative link, `[the previous post](../<slug>/)`. A mention of a later
post goes through the `post` shortcode, which renders a link once that post is published and plain text until
then, so no post ever links to a page that is not there yet:

```markdown
{{</* post "<slug>" "the next post" */>}}
```

Every post ends with a link to the part before it and the part after it in its series, from the dates, among the
posts published so far.

### Images

The images of a post sit next to its `index.md`.

```markdown
![Alt text](shot@2x.png "Optional caption, Markdown allowed")
```

- An image on its own line becomes a framed figure; the title is its caption.
- `shot@2x-dark.png` next to `shot@2x.png` is served to readers in dark mode.
- `@2x` in the name marks a retina capture, shown at half its pixel size.
- `{.plain}` on the line after the image drops the frame, for diagrams and transparent images.

## Code behind the posts

Every number and snippet in a post comes from the Go module in its `code/` folder, pinned to a published tag of the
package it describes. CI runs each one before building the site, so a post cannot quote output the code no longer
produces, and Hugo leaves the folder out of the published site.

```shell
cd content/posts/<post>/code && go run .
```

A draft may be written against a release that is not tagged yet. Its module requires the coming tag, and a
git-ignored `go.work` beside it replaces that module with the sibling checkout for `go run .` meanwhile:

```
go 1.27

use .

replace github.com/gravitton/<package> => ../../../../../<package>
```

CI skips such a module with a warning while the post is a draft and fails on it once the post is published.

## Publishing

Pushing to `main` builds and deploys. In the repository settings, Pages must use **GitHub Actions** as its source.

The repository is the organization's root site, `gravitton.github.io`, and the blog is its `/blog/`: Hugo builds
into `public/blog`, and the files of `root/`, the `robots.txt` with the sitemap and a page that redirects to the
blog, go to the root beside it.


[ico-workflow]:             https://img.shields.io/github/actions/workflow/status/gravitton/gravitton.github.io/main.yml?branch=main&style=flat-square
[ico-website]:              https://img.shields.io/website?url=https%3A%2F%2Fgravitton.github.io%2Fblog%2F&style=flat-square&up_color=e8883a

[link-workflow]:            https://github.com/gravitton/gravitton.github.io/actions
[link-website]:             https://gravitton.github.io/blog/
[link-hugo]:                https://gohugo.io
