-- Owner: academics. New schema only. Logical owner IDs point to identity.
-- Allocate one row per term, changed date, user timetable and recurring
-- class or appointment. Weekly occurrences are derived, never replicated.
-- Validate SELECT count(*) FROM academics.entries e JOIN academics.timetables b
-- ON b.id=e.timetable_id JOIN academics.terms t ON t.id=b.term_id
-- WHERE e.last_week>t.weeks OR e.on_date NOT BETWEEN t.starts_on
-- AND t.starts_on + t.weeks*7-1; expect zero. Abort on migration failure.
-- Restore matching database and files together after any committed edits.
CREATE SCHEMA academics;
CREATE TABLE academics.terms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE CHECK (length(name) BETWEEN 1 AND 48),
    starts_on date NOT NULL CHECK (extract(isodow FROM starts_on)=1),
    weeks integer NOT NULL CHECK (weeks BETWEEN 1 AND 52),
    closed boolean NOT NULL DEFAULT false,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0)
);
CREATE TABLE academics.adjustments (
    term_id uuid NOT NULL REFERENCES academics.terms(id),
    on_date date NOT NULL,
    follows date CHECK (follows<>on_date),
    reason text NOT NULL CHECK (length(reason) BETWEEN 1 AND 64),
    PRIMARY KEY(term_id,on_date)
);
CREATE TABLE academics.timetables (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    term_id uuid NOT NULL REFERENCES academics.terms(id),
    owner_id uuid NOT NULL,
    revision bigint NOT NULL DEFAULT 0 CHECK (revision>=0),
    UNIQUE(term_id,owner_id)
);
CREATE TABLE academics.entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    timetable_id uuid NOT NULL REFERENCES academics.timetables(id),
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 80),
    location text NOT NULL CHECK (length(location)<=80),
    teacher text NOT NULL CHECK (length(teacher)<=48),
    begins text NOT NULL CHECK (begins ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    ends text NOT NULL CHECK (ends ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$' AND ends>begins),
    weekday integer NOT NULL,
    first_week integer NOT NULL,
    last_week integer NOT NULL,
    step integer NOT NULL,
    on_date date,
    CHECK ((on_date IS NULL AND weekday BETWEEN 1 AND 7 AND first_week>=1 AND last_week BETWEEN first_week AND 52 AND step IN (1,2))
     OR (on_date IS NOT NULL AND weekday=0 AND first_week=0 AND last_week=0 AND step=0 AND teacher=''))
);
CREATE INDEX entries_by_timetable ON academics.entries(timetable_id,begins,id);
