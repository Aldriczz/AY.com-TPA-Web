# Design

Reading this as: a social client for people in small communities, in a language built from the AY monogram.

Dial: ENERGY 2 / RHYTHM 2 / MOTION 1

- Energy 2: the feed belongs to the posts, so only the rail, the main action and the active marks are loud.
- Rhythm 2: lists stay regular for scanning, and the head of a profile, a community or a sign-in page breaks the pattern.
- Motion 1: colour changes on hover and press, one short entrance for a dialog, one stamp when a like or repost turns on. Nothing moves with the reduced motion setting.

## Colours

The values are the tokens at the top of `src/app.css`.

| Use | Light | Dark | Reason |
| --- | --- | --- | --- |
| Rail | `#0b0d10` | `#000000` | The monogram stands on black, so the navigation does too in both themes. |
| Ground | `#eceff2` | `#000000` | Darker or lighter than the cards, so a post has an edge without a shadow. |
| Card | `#ffffff` | `#0b0d0f` | Text gets the calmest surface. |
| Accent | `#006db8` | `#1da1f2` | The blue that the client always had. In light it is deeper, because white text on `#1da1f2` has a contrast of only 2.8 to 1. |
| Text | `#0b0d10`, `#4a5560` | `#f2f5f7`, `#aab5be` | Two levels: what a person wrote, and what describes it. |
| Sign-in panel | `#006db8` | `#101316` | In black the monogram carries the blue, so the page stays black. |

Black is the default, and the page is black from its first paint. The monogram stands on black, and pictures and the one blue are the brightest things on the page. A person can change to light, and the choice is kept.

Red, green and amber appear only for an error, a success and something that waits, always with words.

## Type

- Headings: Bahnschrift, then DIN Alternate, then Avenir Next. Its straight strokes and open angles are close to the letters of the monogram. These are system fonts, so nothing is loaded, and a Mac or a phone shows a relative and not the same letters.
- Text: the interface font of the system, because it is the most readable one at small sizes on each device.
- Steps: 13, 14, 16, 18, 22 and 30 px, in rem, so that the text size setting scales all of them.

## Motif

The long stroke of the monogram, 27.6 degrees from vertical.

- The current page in the rail, the active tab, the main button, the category mark and the verified mark are cut at this angle: one shape means "here" or "do this".
- A banner is cut by it too, beside the name and not above it.
- The sign-in pages show the stroke at full height.

## Layout

- Posts are cards with a gap, because a card can carry a picture to its edges and still end clearly.
- The side column scrolls with the page, so the wheel works everywhere, and it leaves below 1180 px.
- The rail becomes icons below 1020 px and a bottom bar with a menu below 700 px, where the text column would become too narrow.
- Radius: 3 px for marks, 8 px for controls and cards, 14 px for dialogs. Pictures of people are rounded squares, like the cards.
- Shadow is only for what floats: dialogs and menus.
- Icons are one drawn set in `src/components/Icon.svelte`: square ends and sharp corners, like the monogram.

## States

- Loading shows the shape of what comes. Empty says why and what fills it. An error says what failed and offers another try.
- Every text and background pair of the tokens has at least 4.5 to 1, every control border at least 3 to 1.
