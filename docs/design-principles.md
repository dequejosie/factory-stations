# Design principles

Every change is checked against these. Add new principles at the bottom in the same shape.

## 1. A good design is easier to change
Make code replaceable: callers depend on a small, stable interface, not on how it works inside.

Violation signs:
- Replacing one piece (a library, a data source, a UI part) forces edits in many callers.
- Callers reach into another piece's internals.
- A choice that is hard to undo is made without a stated reason.

## 2. DRY means one home for each piece of knowledge
DRY is about duplicated knowledge, not duplicated lines. Two similar blocks that change for different reasons are fine. One rule, value or format written in two places is not.

Test: when one facet of the behavior changes, do I edit more than one place?

Violation signs:
- The same rule, constant, format or business logic is written in several places, even if the code looks different.
- A new copy is added next to an existing helper that already holds that knowledge.

## 3. Components are self-contained, independent, and have one purpose
Each module, component or layer does one well-defined job, can be understood and tested alone, and talks to others only through its interface.

Violation signs:
- A component needs a long list of things from other components to work.
- One component has two unrelated reasons to change.
- A lower layer knows about a higher layer (for example, data code that knows about the screen).

## 4. Keep the architecture flexible, so decisions can be reversed
We don't know what the future holds. Prefer choices that are cheap to undo, and put off choices that are not until we have to make them.

Violation signs:
- A one-way door (a data format, public API, vendor or framework lock-in) is added with no stated reason and no way back.
- A decision is made now that the current task doesn't need.
- Undoing the change would mean a migration or a rewrite instead of a small edit.
