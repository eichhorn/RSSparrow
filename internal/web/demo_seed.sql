WITH guest AS (
 INSERT INTO users(login,verifier,role,cache_all) VALUES ('guest',$1,'User',false) RETURNING id
), source AS (
 INSERT INTO feeds(owner,url,title,due)
 SELECT id,'https://example.invalid/sparrow','Sparrow Field Notes','infinity' FROM guest RETURNING owner,id
)
INSERT INTO articles(owner,feed,uid,title,url,content,published)
SELECT owner,id,decode(md5(title),'hex'),title,'https://example.invalid/'||n,body,
 extract(epoch FROM now())::bigint-n*3600
FROM source CROSS JOIN (VALUES
 (1,'Welcome to RSSparrow','Try starring a story or saving it for later. This shared library resets daily.'),
 (2,'Why sparrows take dust baths','A shallow dip in dry soil helps small birds care for their feathers. Look for little hollows along a sunny path.'),
 (3,'A morning with the dawn chorus','Start with one familiar call. Listen for a second voice between the notes, then follow it across the garden.')
) AS examples(n,title,body)
