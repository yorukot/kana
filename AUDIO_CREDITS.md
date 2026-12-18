# Pronunciation recordings

Kana includes two sets of 45 recordings, one for each distinct sound. お and を share one. Both sets come from Wikimedia Commons. Each set has a single speaker.

## Sources and licences

### Clear voice (default)

- **Speaker:** [Fukujinzuke](https://commons.wikimedia.org/wiki/Category:Lingua_Libre_pronunciation_by_Fukujinzuke), recorded with [Lingua Libre](https://lingualibre.org)
- **Licence:** [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/) (CC BY 4.0)
- **Files:** `web/public/audio/clear/`
- **Changes:** trimmed, filtered, faded, matched in loudness and converted to MP3, as described below

If you pass Kana on, keep this credit. The app also shows it under Settings.

### Archive voice

- **Speaker:** Hakatanoshio117117, uploaded to Wikimedia Commons in 2009
- **Licence:** public domain, released by the speaker
- **Files:** `web/public/audio/archive/`
- **Changes:** as above, and also: the best of three takes selected, clipped peaks repaired, background noise reduced

## What is known about the speakers

| | Clear | Archive |
| --- | --- | --- |
| States that Japanese is their first language | **No public statement found** | Yes, on their Japanese Wikipedia user page |
| Quality of the originals | Clean | Short and noisy. The ま and ら rows are partly clipped |

No openly licensed set was found that is both clear and by a speaker who states that Japanese is their first language. The clear set is the default because a learner has to be able to tell the sounds apart. You can switch under Settings → Sound.

## How they were checked

**Nobody has listened to these recordings as part of building Kana.** They were checked by measurement, and by an offline Japanese speech recogniser (`vosk-model-small-ja-0.22`, limited to single kana):

| | Clear | Archive |
| --- | --- | --- |
| Recognised correctly at the first guess | 43 of 45 | 21 of 45 |
| Correct sound among the first five guesses | 45 of 45 | 32 of 45 |
| Length | 350 to 639 ms | 203 to 507 ms |
| Loudness of the loudest 60 ms (K-weighted) | −19.5 to −19.4 dB | −20.6 to −19.4 dB |
| Highest peak | −14.0 to −9.3 dBFS | −14.2 to −6.4 dBFS |

In the clear set the recogniser took ほ for お and わ for は at the first guess. Single syllables are hard for a recogniser that was made for sentences, so a miss does not prove that a recording is bad. A hit does not prove natural pronunciation either. Please listen to both sets, ideally with somebody who speaks Japanese.

For す and ほ, the clear set uses the speaker's recordings of ス and ホ. The sounds are the same and those two recordings are clearer.

## Processing

`tools/audio/build.py` makes every file from the originals:

1. Filter out rumble below 85 Hz
2. Trim silence and fade the edges
3. Match the loudness and limit the peaks
4. Save as a mono MP3 at 96 kbit/s

For the archive set it first picks the cleanest of the three takes, rebuilds clipped peaks, and lowers the background noise by 12 dB. Pitch and speed are never changed.

`tools/audio/sources.json` lists the address and SHA-256 checksum of every original. To build the files again:

```sh
pip install numpy scipy    # ffmpeg with libmp3lame is also needed
python tools/audio/build.py /tmp/kana-originals
```

## Replace a recording

Put a short mono MP3 at `web/public/audio/<voice>/<sound>.mp3`, with the same name as the file it replaces, and run `make build`. Keep the loudness near that of the others, use one speaker for the whole set, and update this page.

## Sources that were not used

| Source | Reason |
| --- | --- |
| MIT OpenCourseWare | Non-commercial licence, and no single kana |
| Tofugu / WaniKani recordings on Commons | Words, not single kana |
| wsignal.sakura.ne.jp | No licence stated |
| Amitaro's voice material | The terms could not be read |
| "Kana Sounds" data set on Hugging Face | Labelled CC BY 4.0, but the recordings appear to come from another app, so the label could not be trusted |

## Every file

| Kana | File | Clear: original | Uploaded | Archive: original | Uploaded |
| --- | --- | --- | --- | --- | --- |
| あ | `a.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-あ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%82.wav) | 2026-11-06 | [Ja-A.oga](https://commons.wikimedia.org/wiki/File:Ja-A.oga) | 2009-10-04 |
| い | `i.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-い.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%84.wav) | 2026-10-20 | [Japanese I.ogg](https://commons.wikimedia.org/wiki/File:Japanese_I.ogg) | 2009-10-04 |
| う | `u.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-う.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%86.wav) | 2026-10-05 | [Japanese U.ogg](https://commons.wikimedia.org/wiki/File:Japanese_U.ogg) | 2009-10-04 |
| え | `e.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-え.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%88.wav) | 2026-11-06 | [Ja-E.oga](https://commons.wikimedia.org/wiki/File:Ja-E.oga) | 2009-10-04 |
| お、を | `o.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-お.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%8A.wav) | 2026-11-06 | [Japanese O.ogg](https://commons.wikimedia.org/wiki/File:Japanese_O.ogg) | 2009-10-04 |
| か | `ka.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-か.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%8B.wav) | 2026-11-06 | [Ja-Ka.oga](https://commons.wikimedia.org/wiki/File:Ja-Ka.oga) | 2009-10-14 |
| き | `ki.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-き.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%8D.wav) | 2026-11-06 | [Japanese ki.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ki.ogg) | 2009-10-14 |
| く | `ku.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-く.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%8F.wav) | 2026-11-06 | [Japanese ku.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ku.ogg) | 2009-10-14 |
| け | `ke.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-け.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%91.wav) | 2026-11-06 | [Japanese ke.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ke.ogg) | 2009-10-14 |
| こ | `ko.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-こ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%93.wav) | 2026-11-06 | [Japanese ko.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ko.ogg) | 2009-10-14 |
| さ | `sa.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-さ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%95.wav) | 2026-11-06 | [Japanese sa.ogg](https://commons.wikimedia.org/wiki/File:Japanese_sa.ogg) | 2009-10-31 |
| し | `shi.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-し.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%97.wav) | 2026-11-06 | [Japanese shi.ogg](https://commons.wikimedia.org/wiki/File:Japanese_shi.ogg) | 2009-10-31 |
| す | `su.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ス.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%B9.wav) | 2026-11-05 | [Japanese su.ogg](https://commons.wikimedia.org/wiki/File:Japanese_su.ogg) | 2009-10-31 |
| せ | `se.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-せ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%9B.wav) | 2026-10-19 | [Japanese se.ogg](https://commons.wikimedia.org/wiki/File:Japanese_se.ogg) | 2009-10-31 |
| そ | `so.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-そ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%9D.wav) | 2026-10-19 | [Ja-So.oga](https://commons.wikimedia.org/wiki/File:Ja-So.oga) | 2009-10-31 |
| た | `ta.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-た.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%9F.wav) | 2026-10-19 | [Japanese ta.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ta.ogg) | 2009-10-31 |
| ち | `chi.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ち.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%A1.wav) | 2026-10-05 | [Japanese ti.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ti.ogg) | 2009-10-31 |
| つ | `tsu.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-つ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%A4.wav) | 2026-10-19 | [Japanese tsu.ogg](https://commons.wikimedia.org/wiki/File:Japanese_tsu.ogg) | 2009-10-31 |
| て | `te.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-て.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%A6.wav) | 2026-11-06 | [Japanese te.ogg](https://commons.wikimedia.org/wiki/File:Japanese_te.ogg) | 2009-10-31 |
| と | `to.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-と.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%A8.wav) | 2026-11-06 | [Japanese to.ogg](https://commons.wikimedia.org/wiki/File:Japanese_to.ogg) | 2009-10-31 |
| な | `na.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-な.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AA.wav) | 2026-11-06 | [Japanese na.ogg](https://commons.wikimedia.org/wiki/File:Japanese_na.ogg) | 2009-11-22 |
| に | `ni.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-に.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AB.wav) | 2026-11-06 | [Japanese ni.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ni.ogg) | 2009-11-22 |
| ぬ | `nu.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ぬ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AC.wav) | 2026-10-19 | [Japanese nu.ogg](https://commons.wikimedia.org/wiki/File:Japanese_nu.ogg) | 2009-11-22 |
| ね | `ne.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ね.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AD.wav) | 2026-10-05 | [Japanese ne.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ne.ogg) | 2009-11-22 |
| の | `no.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-の.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AE.wav) | 2026-11-06 | [Japanese no.ogg](https://commons.wikimedia.org/wiki/File:Japanese_no.ogg) | 2009-11-22 |
| は | `ha.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-は.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%AF.wav) | 2026-11-06 | [Japanese ha.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ha.ogg) | 2009-11-22 |
| ひ | `hi.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ひ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%B2.wav) | 2026-10-05 | [Japanese hi.ogg](https://commons.wikimedia.org/wiki/File:Japanese_hi.ogg) | 2009-11-22 |
| ふ | `fu.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ふ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%B5.wav) | 2026-10-05 | [Japanese hu.ogg](https://commons.wikimedia.org/wiki/File:Japanese_hu.ogg) | 2009-11-22 |
| へ | `he.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-へ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%B8.wav) | 2026-11-06 | [Japanese he.ogg](https://commons.wikimedia.org/wiki/File:Japanese_he.ogg) | 2009-11-22 |
| ほ | `ho.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ホ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%83%9B.wav) | 2026-11-02 | [Japanese ho.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ho.ogg) | 2009-11-22 |
| ま | `ma.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ま.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%BE.wav) | 2026-10-19 | [Japanese ma.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ma.ogg) | 2009-11-29 |
| み | `mi.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-み.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%81%BF.wav) | 2026-10-19 | [Japanese mi.ogg](https://commons.wikimedia.org/wiki/File:Japanese_mi.ogg) | 2009-11-29 |
| む | `mu.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-む.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%80.wav) | 2026-10-19 | [Japanese mu.ogg](https://commons.wikimedia.org/wiki/File:Japanese_mu.ogg) | 2009-11-29 |
| め | `me.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-め.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%81.wav) | 2026-11-06 | [Japanese me.ogg](https://commons.wikimedia.org/wiki/File:Japanese_me.ogg) | 2009-11-29 |
| も | `mo.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-も.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%82.wav) | 2026-11-06 | [Japanese mo.ogg](https://commons.wikimedia.org/wiki/File:Japanese_mo.ogg) | 2009-11-29 |
| や | `ya.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-や.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%84.wav) | 2026-11-06 | [Japanese ya.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ya.ogg) | 2009-11-29 |
| ゆ | `yu.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ゆ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%86.wav) | 2026-10-19 | [Japanese yu.ogg](https://commons.wikimedia.org/wiki/File:Japanese_yu.ogg) | 2009-11-29 |
| よ | `yo.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-よ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%88.wav) | 2026-10-19 | [Japanese yo.ogg](https://commons.wikimedia.org/wiki/File:Japanese_yo.ogg) | 2009-11-29 |
| ら | `ra.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ら.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%89.wav) | 2026-10-19 | [Japanese ra.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ra.ogg) | 2009-11-29 |
| り | `ri.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-り.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%8A.wav) | 2026-10-19 | [Japanese ri.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ri.ogg) | 2009-11-29 |
| る | `ru.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-る.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%8B.wav) | 2026-10-19 | [Japanese ru.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ru.ogg) | 2009-11-29 |
| れ | `re.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-れ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%8C.wav) | 2026-10-19 | [Japanese re.ogg](https://commons.wikimedia.org/wiki/File:Japanese_re.ogg) | 2009-11-29 |
| ろ | `ro.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ろ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%8D.wav) | 2026-10-19 | [Japanese ro.ogg](https://commons.wikimedia.org/wiki/File:Japanese_ro.ogg) | 2009-11-29 |
| わ | `wa.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-わ.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%8F.wav) | 2026-11-06 | [Japanese wa.ogg](https://commons.wikimedia.org/wiki/File:Japanese_wa.ogg) | 2009-11-29 |
| ん | `n.mp3` | [LL-Q5287 (jpn)-Fukujinzuke-ん.wav](https://commons.wikimedia.org/wiki/File:LL-Q5287_(jpn)-Fukujinzuke-%E3%82%93.wav) | 2026-11-06 | [Japanese N.ogg](https://commons.wikimedia.org/wiki/File:Japanese_N.ogg) | 2009-11-29 |
