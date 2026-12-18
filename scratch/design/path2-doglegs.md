# Path 2: lanes and doglegs in the board router

## The defect the measures showed

The prototype router lays its parallel ribbons in the same clear columns and
lets them stack: the touch count stays 0, yet the crossings stay above the
bridge stand (43 against 39) because ribbons that share a column cross every
horizontal run that leaves it, and they stack with no room between them. The
bridge draws its jogs in lanes (imageLaneStep); the router has no lanes.

## Lanes inside a column

1. A column earns its lanes only when two or more ribbons ride it across one
   row band: the column width is the room of the clear gap, and a ribbon stands
   at `column centre + lane * laneStep`, lane counted from the entry order of
   the ribbons (the order of their sources, stable, so the picture never
   shuffles between runs).
2. A ribbon whose lane would leave the gap walks its dogleg: at the band edge
   it steps one lane sideways (the board's dogleg), rides the next lane, and
   steps back to its face column above the next band. Each step costs the
   router two bends; the price already counts bends, so a dogleg is taken only
   when the crossing it removes is dearer than the bends it pays.
3. The history of PathFinder prices the lanes: a lane cell an earlier ribbon
   rode is dearer, so the second ribbon in a column takes the next lane instead
   of stacking on the first.

## The measures that guard it

- touches stay 0 against the touch measure of the prototype;
- crossings of the deps graph must fall under 39, the bridge stand;
- the love graph keeps its bridge stand: the router stays a scratch tool and
  the prototype never paints over the bridge picture.

## The risk, named

Lanes widen the picture: a column of three ribbons stands three lane steps
wide, and the row gaps may need to grow to keep the lanes clear of the boxes
above and below. If the deps picture grows taller for fewer crossings, the
measure decides: crossings down and touches 0 win, everything else dies.
