-- The climax count moves out of the mode name (brainstorm-tools-2) and into a
-- `climaxes` block attribute (brainstorm-tools + climaxes=2). Bare `brainstorm`
-- blocks predate the numbered names and get a count of 1.
INSERT INTO block_attributes (block_id, key, value)
SELECT id, 'climaxes', COALESCE(substring(mode FROM '-([123])$'), '1')
  FROM blocks
 WHERE mode IN ('brainstorm', 'brainstorm-1', 'brainstorm-2', 'brainstorm-creative-2',
                'brainstorm-tools-1', 'brainstorm-tools-2', 'brainstorm-tools-3',
                'revise-outline-1', 'revise-outline-2', 'revise-outline-3')
ON CONFLICT (block_id, key) DO UPDATE SET value = EXCLUDED.value;

UPDATE blocks
   SET mode = regexp_replace(mode, '-[123]$', '')
 WHERE mode IN ('brainstorm-1', 'brainstorm-2', 'brainstorm-creative-2',
                'brainstorm-tools-1', 'brainstorm-tools-2', 'brainstorm-tools-3',
                'revise-outline-1', 'revise-outline-2', 'revise-outline-3');

-- Seed each document from its last such block, so the next block added starts
-- from the same count.
INSERT INTO document_attributes (document_id, key, value)
SELECT DISTINCT ON (b.document_id) b.document_id, 'climaxes', a.value
  FROM blocks b
  JOIN block_attributes a ON a.block_id = b.id AND a.key = 'climaxes'
 ORDER BY b.document_id, b.position DESC, b.id DESC
ON CONFLICT (document_id, key) DO NOTHING;
