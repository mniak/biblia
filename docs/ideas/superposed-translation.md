# Superposed translation

An idea at the concept stage, recorded on 2026-12-27. Nothing here is implemented. Anything presented as a proposal or
suggestion has not been decided yet.

## The idea

A website that represents several possible translations and readings of the biblical text without placing them side by
side, so the page stays uncluttered. The reader hovers or clicks to see the other forms. This applies to words,
expressions, word order and, in complex passages, the whole verse.

It needs a data structure that represents this semantic superposition, so that readers can choose what suits them and
write their own readings. The origin of each one is tracked, making clear what comes from a published translation and
what is someone's free retelling.

## Goals

1. **Study:** see the variants where the meaning really changes and reach an understanding to keep in mind.
2. **Translate:** make a translation from scratch, open to collaborators, that can change over time and leaves each
   person free to translate according to their own understanding.

## The curation concern

Merging contributions into a single text would require a moderator. If that moderator is me, the risk is being so
democratic that I override what I understood, or controlling so much that I lose collaborators. There is also the risk
of being wrong, since I am not a specialist, even if I lead well.

The solution imagined is to accept contributions from several people and keep a *director's cut*: the version I consider
the best, without preventing others from making their own.

## Proposed model

### Anchored in the original

The common axis is the Hebrew, Aramaic or Greek text, not a translation. Each reading says which elements of the
original it covers and how it renders them. The alignment is many-to-many.

### Nested choice points

An AND/OR graph (*packed forest*):

- **AND node:** the unit is made of these parts;
- **OR node:** the unit can be read in one of these ways.

```
Genesis 1:2
└─ OR
   ├─ [whole verse] free paraphrase
   └─ AND
      ├─ rúaḥ ʾelohim
      │   ├─ "the Spirit of God"
      │   ├─ "a wind from God"
      │   └─ "a mighty wind"
      └─ meraḥefet
          ├─ "hovered"
          └─ "was moving"
```

Word, expression, clause and verse use the same mechanism at different heights. Order is also a node, whose alternatives
use the same parts in different sequences.

### Dependencies between choices

Choices are not independent:

- **grammar:** changing one word may change articles and adjectives;
- **interpretation:** the reading of Genesis 1:1 affects the beginning of verse 2;
- **consistency:** a decision about a term may hold for a chapter or a book.

Constraints (A requires B, A excludes C) and linked groups are needed. For agreement, the suggestion is to start with
ready-made phrases instead of generating them from lemma, gender, number and tense.

### Layers of difference

| Layer | Question | Example |
|---|---|---|
| Textual | What is written in the manuscripts? | variants between Greek editions |
| Interpretive | What does it mean? | ἄνωθεν: "again" or "from above" |
| Stylistic | How to say it in the target language? | "hovered" or "was moving" |

### Provenance

Each alternative records who, where, when and what kind: published translation, user or AI.

A composition has provenance too. Mixing passages from two translations produces a text that belongs to neither. The
status is computed from the choices, never declared by hand:

- the intact text of one edition;
- a composition of published passages;
- contains a personal retelling.

One personal fragment marks the whole verse. Provenance does not guarantee fidelity: some published translations are
very free.

## Corpus and editions

| | Corpus | Edition |
|---|---|---|
| What it is | all proposed readings | a selection from the corpus |
| How many | one, shared | as many as people want |
| Who decides | hardly anyone "wins" | its editor, alone |
| Criterion | is it defensible and justified? | is it the one I find best? |

The *director's cut* is an edition. Rejecting a proposal there does not remove it from the corpus. Someone else can
inherit an edition and change only what they want:

```
Maria's edition = André's edition + 14 different choices
```

### Moderating the corpus

The question changes from "is it right?" to "can it get in?". A proposal:

- states which passage of the original it translates;
- comes with a justification;
- does not duplicate another reading;
- has a license that allows reuse.

A weak reading may get in marked as speculative or contested.

### Recording choices

Each choice in an edition may have:

- **reason:** grammar, context, tradition or style;
- **confidence:** firm, probable or in doubt;
- **support and objections:** including from specialists, by name.

The suggestion is not to decide by vote: popularity measures what sounds familiar, not what is faithful.

### A translation that is alive and stable

- The corpus changes continuously.
- Editions publish fixed versions.
- Whoever inherits an edition is told about changes and decides whether to accept them.
- The history shows what changed and why.

## In study

The reader filters what changes the meaning, reads the reasons, chooses and takes notes. The choice is already a line of
their edition, so studying and translating are the same act. For memorizing, one main text and a short sentence about
the doubt are worth more than all the variants.

## Interface

- A discreet mark only where there is relevant divergence, with intensity according to the layer.
- Hovering shows and clicking switches; on phones, only touch.
- Reading profiles, such as "more literal" or "more fluent", settle many choices at once.

## Risks

- **Copyright:** NVI, ARA and Jerusalem, among others, are protected, even in fragments. Start with public domain or
  openly licensed texts.
- **Alignment:** this is the heavy work. Some translations only align at verse level, and the model must accept that.
- **Collaborators:** being able to create another edition is not enough. Answering proposals, explaining rejections and
  giving credit matter more than the data model.
- **Working alone:** this is the most likely start, so the project must be worth it for one's own study.

## Open questions

- **License of contributions:** decide early, because changing it later requires the agreement of every author. The main
  choice is whether derived editions must stay open (CC BY-SA) or not (CC BY or CC0).

## Suggested next step

Model about ten difficult verses by hand, starting with Genesis 1:1–3 and John 3:3, to test the model.
