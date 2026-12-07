package db

// schemaV4SectionDefault makes section grouping the default for existing lists.
const schemaV4SectionDefault = `
UPDATE lists SET group_by = 'section' WHERE group_by = '' OR group_by = 'none';
`
