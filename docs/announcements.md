---
title: "Announcements"
description: "How to put the team's news at the top of the dashboard and the presentation page, from the Admin page or from scp.yaml, and what a reader sees."
group: The portal
order: 32
---

# Announcements

The portal carries the team's news: an event with a sign-up link, planned maintenance, a change everyone must know about. This page is
for the administrator who writes announcements in the portal and the operator who sets them in `scp.yaml`.

## What an announcement is

An announcement shows at the top of the dashboard and of `/present` while its time lasts, and goes away by itself. It is plain text
with one link, never HTML or Markdown: a title, a line of text, when and where, a link with its words, and a tone.

It is drawn by the `announcements` element of a page's layout ([the design mode](dashboard.md#layouts-and-the-design-mode)); move it
like any other, and a page without the element shows none. In the built-in layouts it is the first row of the dashboard and the row
below the strip on `/present`.

## What a reader sees

- At most three show at once: notices first, then events, then the rest, each by its start (the soonest first).
- Times are shown as written: 18:00 at `+01:00` reads 18:00 on every screen.
- A reader can dismiss one on the dashboard (it stays dismissed in that browser until it is edited). The dismissals are kept in the
  cookie `scp-announcements`.
- On `/present` none is dismissible, and where the announcement has room (a desk or a wall) its link also shows as a QR code for a
  phone.
- A signed-in announcement is never sent to the public, on any page or in the API: only a signed-in viewer who may see private
  repositories gets it.

## From the Admin page

Administrators write them in the *Admin* page's *Announcements* section ([The admin page](admin.md)): the title, a line, when it
starts and ends, where, a link and its words, the tone (*Event*, *Announcement* or *Notice*, each in a colour of its own, never a
health colour), the language of its text, the pages it shows on (the dashboard, `/present` or both), who sees it (everyone, or
viewers who see private repositories only), when it shows and until when. *Published* off keeps it as a draft. The preview beside
the form is the card the pages draw.

They are saved in the store (the document `announcements`), synced to disk before the save is acknowledged. A save based on a list
someone else changed since is refused.

## From scp.yaml

The deployment sets them in `announcements[]`, checked by `scp config check`:

```yaml
announcements:
  - id: team-day-2026
    title: Team day at the makerspace
    text: Bring a laptop and a friend.
    tone: event                        # event, info, notice
    starts: "2026-11-26T18:00:00+01:00"
    ends: "2026-11-26T23:00:00+01:00"  # also when it stops showing; else until is required
    place: The makerspace, room 2
    link: { label: Sign up here, url: "https://example.org/sign-up" }
    lang: en
    pages: [dashboard, present]        # one or both
    audience: everyone                 # or signed-in
```

The *Admin* section lists them as *from scp.yaml*, and an administrator may change or remove them there, the change kept in the store
until `scp.yaml` has it. [The admin page](admin.md) tells how the file and the store meet.

## The fields

| Field | Default | Rules |
|---|---|---|
| `id` | required | lower-case letters, digits and dashes, at most 63 characters; used once |
| `title` | required | one line, at most 80 characters |
| `text` | none | one line, at most 280 characters |
| `tone` | `info` | `event`, `info` (shown as *Announcement*) or `notice` |
| `starts`, `ends` | none | when the event is: RFC 3339 times with their offset; `ends` is after `starts` |
| `place` | none | one line, at most 80 characters |
| `link` | none | `label` (at most 40 characters) and `url` together; the address is https only, with a host and no user name, at most 2,048 bytes |
| `lang` | none | the language of the title and text, a tag such as `nb` or `en-GB`, so a screen reader reads it right |
| `pages` | both | `dashboard`, `present` or both |
| `audience` | `everyone` | `everyone`, or `signed-in`: only signed-in viewers who see private repositories ([Who sees what](visibility.md)) |
| `from` | at once | when it starts to show |
| `until` | `ends` | when it stops showing; required unless `ends` is set, and after `from` |
| `published` | `true` | `false`: a draft, shown only in *Admin* |

`scp.yaml` holds at most 20 announcements, and a save in *Admin* is refused when the list would hold more than 20 in all.
