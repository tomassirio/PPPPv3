-- Where each game last stood outdoors: the map's number in group 0 and the tile, so a Pib in a house or a
-- cave is still at its door (the signed-out stage shows them there). Null until a report from outdoors.
ALTER TABLE progress ADD COLUMN out_num smallint, ADD COLUMN out_x smallint, ADD COLUMN out_y smallint;
ALTER TABLE genesis_progress ADD COLUMN out_num smallint, ADD COLUMN out_x smallint, ADD COLUMN out_y smallint;
