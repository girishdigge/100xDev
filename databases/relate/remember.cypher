UNWIND $episodes AS m
CREATE (ep:Episode {id: m.id, session: m.session, kind: m.kind, at: datetime(m.at), text: m.text})
CREATE (f:Fact {id: m.factId, text: m.fact, slot: m.slot, validFrom: datetime(m.validFrom),
                recordedAt: datetime(m.at), embedding: vector(m.embedding, 4, FLOAT32)})
CREATE (f)-[:FROM]->(ep)
WITH ep, f, m
CALL (ep, f, m) {
  UNWIND m.about AS key
  MATCH (n:Entity {key: key})
  CREATE (ep)-[:MENTIONS]->(n), (f)-[:ABOUT]->(n)
}
CALL (f) {
  MATCH (old:Fact {slot: f.slot}) WHERE old.recordedAt < f.recordedAt AND old.closedAt IS NULL
  SET old.validTo = f.validFrom, old.closedAt = f.recordedAt
  CREATE (f)-[:SUPERSEDES]->(old)
  RETURN count(old) AS replaced
}
RETURN ep.id AS episode, f.text AS fact, replaced;
