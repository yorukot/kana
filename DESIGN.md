# Design

Kana should feel like a good practice sheet: one character, plenty of room, a pencil mark when you are done. This page records the decisions, so that later changes fit.

## What other apps do

Looked at on 18 December 2026, on a desktop and a phone screen.

| App | Seen | Worth learning | Avoided here |
| --- | --- | --- | --- |
| Duolingo | Landing page | One dominant action per screen | Mascot, streak pressure |
| Drops | Landing page | One bold, flat field of colour carries the identity | Decoration that competes with the content |
| Mochi | Landing page, welcome screen | Restraint. Content first, little interface around it | An empty start that the learner has to fill |
| KanaDojo | Start dialog, kana page | Covers the whole set at a glance | A setup dialog before the first question, two competing accent colours |
| Kana Pro | Quiz | Starts at once | Multiple choice, which tests recognition. Navigation and promotions stay visible while answering |
| Monkeytype | Typing screen | Everything else recedes while you type | Speed as the goal |
| Linear | Landing page | Tight type hierarchy, few sizes | — |

The lesson screens of Duolingo and Drops need an account and were not seen. Nothing was copied from any of these apps: no layout, artwork, character, wording or asset.

## Principles

1. **One question at a time.** Navigation disappears during practice. Nothing moves except in answer to the learner.
2. **Recall, not recognition.** The learner types the reading. There are no options to choose from.
3. **Start without setup.** Today already knows what to do. One button starts it.
4. **Say what is measured and what is estimated.** Never mix the two, and never show invented numbers.
5. **No pressure.** No streaks, points or guilt. "Done for today" is a good result.

## The idea: marked practice paper

Japanese children learn kana on squared paper with dashed centre lines, and teachers mark it with a pencil that is vermilion at one end and Prussian blue at the other. Kana takes its whole visual language from that object.

| Element | Meaning |
| --- | --- |
| Practice square with dashed centre lines | One character. Used for the question, the chart, Today and the logo |
| Narrow column beside the square | The reading, where furigana is written |
| Red circle (*maru*) | Correct |
| Red cross (*batsu*) | Not correct |
| Flower circle (*hanamaru*) | A whole session without a mistake |

### Memory, drawn in ink

The same signs appear in the chart, on Today and in the legend:

| Sign | Meaning |
| --- | --- |
| Outlined character | Not learned |
| Solid character | Learned. The ink fades as the estimated recall falls |
| Folded red corner | Needs review today |
| Blue ring | Well retained, for three weeks or longer |
| Wavy red underline | Often forgotten: 3 or more of the last 10 answers were wrong |

Every state has its own shape, so none depends on colour alone. Screen readers get the state in words.

## Colour

Blue carries structure. Vermilion carries marks and the one main action on a screen. Everything else is ink on paper. All values are in `web/src/app.css`.

| Token | Light | Dark | Use |
| --- | --- | --- | --- |
| `paper` | `#fbfcfa` | `#10151f` | Page |
| `ink` | `#151e38` | `#edf0f5` | Text, kana |
| `ink-2`, `ink-3` | `#4a5573`, `#667089` | `#aab4c9`, `#8690a8` | Secondary text |
| `rule`, `rule-strong` | `#d5deec`, `#a9b8d4` | `#283349`, `#46557a` | Lines |
| `field` | `#2447a8` | `#1c3278` | The blue field on Today, selected items |
| `blue` | `#2f55b5` | `#5d86e6` | Charts, focus |
| `red` | `#d9402a` | `#e8593f` | Marks |
| `action` | `#cc3a24` | `#d2432c` | Main button |

Dark mode has its own values. It is not an inversion.

## Type

| Face | Use |
| --- | --- |
| Instrument Sans | Interface |
| Klee One | Kana and romaji in practice. It follows handwriting, as school books do, so き, さ, ふ and り look the way they are written |
| Zen Kaku Gothic New, Shippori Mincho | Optional kana faces, for getting used to signs and books |

There are six sizes, from 13 px to a heading that grows with the screen. Numbers in tables have equal widths.

Klee's characters sit 6 to 10% low, which is plain to see inside a square. `tools/fonts/build.py` corrects this and cuts each font down to the characters in use.

## Layout

- **Phone:** navigation at the bottom, within reach of the thumb. During practice the input and buttons stay above the keyboard. The chart opens details in a sheet.
- **Tablet:** the same navigation, with more room for the content.
- **Desktop:** navigation at the top. Today shows the question sheet beside the action. The chart keeps the details open next to it.
- The chart is vertical on narrow screens and horizontal on wide ones, as in Japanese school books and dictionaries.
- Buttons and inputs are at least 44 px high. Exceptions are the logo, the switches in Settings (30 px) and the chart's check box (24 px). The last two also react to a tap on their label.
- Corners are square or nearly so. Lines separate things, not shadows or cards inside cards.

## Practice

- A new character is shown with its reading and sound first, then asked a moment later.
- The answer appears in the same place every time. The square never moves.
- After a right answer, Kana continues by itself after 1.3 seconds. After a wrong one it waits, shows the right reading, and names the character you typed instead.
- Something that is not a kana reading is treated as a typing error and not counted.
- A listening question shows no character until it is answered.

## Motion

Marks are drawn in one quick stroke, and the listening button pulses while a sound plays. Nothing moves for decoration. With "reduce motion" turned on, marks appear at once.

## Charts

- Right and wrong answers use blue and red, with a legend and a table view.
- The forgetting curve shows one chosen card in blue and all others faintly behind it.
- "Measured" and "Estimated" are written on the figures themselves.

## Words

Short, plain sentences. The interface says what happened and what comes next: "Not quite. You typed 'nu', which is ぬ." It neither scolds nor cheers.

## Checks

`make e2e` opens every page at six screen sizes, from 320 to 1920 px wide, and fails on sideways scrolling and targets under 24 px. It also runs the axe accessibility checks on every page in light and dark. An automated check cannot replace a test with a screen reader, which has not been done.
