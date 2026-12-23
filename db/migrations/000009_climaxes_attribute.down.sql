-- Counts that had no numbered mode go to the nearest one that existed.
UPDATE blocks b
   SET mode = CASE b.mode
         WHEN 'brainstorm' THEN 'brainstorm-' || LEAST(c.n, 2)
         WHEN 'brainstorm-creative' THEN 'brainstorm-creative-2'
         ELSE b.mode || '-' || c.n
       END
  FROM (SELECT blocks.id,
               CASE WHEN a.value IN ('1', '2', '3') THEN a.value::int ELSE 1 END AS n
          FROM blocks
          LEFT JOIN block_attributes a ON a.block_id = blocks.id AND a.key = 'climaxes') c
 WHERE c.id = b.id
   AND b.mode IN ('brainstorm', 'brainstorm-creative', 'brainstorm-tools', 'revise-outline');

DELETE FROM block_attributes WHERE key = 'climaxes';
DELETE FROM document_attributes WHERE key = 'climaxes';
