-- The default avatars are the mascot Kun now, not stickers.
--
-- The pool was a column on sticker, so it could only hold stickers of an
-- official pack, one slot each. 21 drawings of Kun fill the 64 slots, so a
-- picture needs several, and the drawings are not stickers and belong in no
-- pack. The slots stay 64: consumers pick with hash(name) % length.
--
-- sticker.avatar_pool_slot is left for a later migration, because the running
-- API still selects it while this one is applied.
--
-- The pictures were uploaded to the image service under this site's client
-- before this migration was written.

CREATE TABLE avatar_pool (
    slot       SMALLINT PRIMARY KEY CHECK (slot >= 0),
    image_hash TEXT NOT NULL CHECK (image_hash <> '')
);

INSERT INTO avatar_pool (slot, image_hash) VALUES
    (0, '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841'),  -- 01-wave
    (1, 'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948'),  -- 02-sleep
    (2, '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502'),  -- 03-surprised
    (3, '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753'),  -- 04-wink
    (4, 'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5'),  -- 05-pout
    (5, '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34'),  -- 06-lollipop
    (6, '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401'),  -- 07-peek
    (7, '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b'),  -- 08-hug-whale
    (8, 'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574'),  -- 09-reading
    (9, '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109'),  -- 10-music
    (10, 'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49'),  -- 13-bubble
    (11, 'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82'),  -- 14-gaming
    (12, 'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d'),  -- 11b-shy
    (13, 'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492'),  -- 12-proud
    (14, 'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970'),  -- 15b-teary
    (15, 'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3'),  -- 17-whale
    (16, 'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15'),  -- 18-chibi
    (17, '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136'),  -- 19-hoodie
    (18, '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3'),  -- 20-umbrella
    (19, '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80'),  -- 21-scarf
    (20, 'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72'),  -- 22-detective
    (21, '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841'),  -- 01-wave
    (22, 'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948'),  -- 02-sleep
    (23, '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502'),  -- 03-surprised
    (24, '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753'),  -- 04-wink
    (25, 'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5'),  -- 05-pout
    (26, '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34'),  -- 06-lollipop
    (27, '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401'),  -- 07-peek
    (28, '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b'),  -- 08-hug-whale
    (29, 'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574'),  -- 09-reading
    (30, '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109'),  -- 10-music
    (31, 'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49'),  -- 13-bubble
    (32, 'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82'),  -- 14-gaming
    (33, 'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d'),  -- 11b-shy
    (34, 'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492'),  -- 12-proud
    (35, 'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970'),  -- 15b-teary
    (36, 'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3'),  -- 17-whale
    (37, 'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15'),  -- 18-chibi
    (38, '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136'),  -- 19-hoodie
    (39, '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3'),  -- 20-umbrella
    (40, '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80'),  -- 21-scarf
    (41, 'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72'),  -- 22-detective
    (42, '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841'),  -- 01-wave
    (43, 'aadc170448e0ef0a54d88eee10cfc05f43ab9e7087016157da94b80f1af44948'),  -- 02-sleep
    (44, '4b9c33f719c709530d26abb7db11028a9ba9f5784b95dcdedcb7ffecc04dc502'),  -- 03-surprised
    (45, '48b690a93bdd3042531ad868e9143420041511c4fd66359ed4eb825131749753'),  -- 04-wink
    (46, 'f6fb2a42b5cc8a9aabae746d5d5490f03ff3a37af7b27debcd28dfa0b76eb6d5'),  -- 05-pout
    (47, '6e06de4887bba22d1c50bf47800395e3857cd2b62b1984d04de542438f469e34'),  -- 06-lollipop
    (48, '99c97711d35b889347ca49896c6256a1f3b4b4b45abdcc6c984348880fadd401'),  -- 07-peek
    (49, '586c3616d5f36c4bafca0c2cc63ace2a959bc8eae0daffa9f995fbd6d84da76b'),  -- 08-hug-whale
    (50, 'd6d03556f515a3ba00c0a6d6d75cf4dd9bd3239ec8855b8e3a244983ded57574'),  -- 09-reading
    (51, '1b8d5cc9f9f162f83319ca0d3004354a7b2bfe4ce4211e1cd5e1a657c7afb109'),  -- 10-music
    (52, 'f6a61d6b4387fead3f36a4267772fa41ef2dd7e1b4026195a0a4c0e8d31c6b49'),  -- 13-bubble
    (53, 'b24f9e16eea7f8fb7f3ed07d68617c62bc62055236e054b95e8d4096c9bfdf82'),  -- 14-gaming
    (54, 'c1fb18840ad02391e286941cf8a6885690b4932a1293a3355950847ed99cd65d'),  -- 11b-shy
    (55, 'e87e5229495650e187973917fa6f920be8c03eb57e31affa5f5fc31b3c245492'),  -- 12-proud
    (56, 'a5dd5897d80a7de650c3fd0294c9a35223c9aa81a8fdec20bab8f995ba00a970'),  -- 15b-teary
    (57, 'b57d7c19cb2f2fd00497b0456d3703382b834f738b892d90723b5444582fffe3'),  -- 17-whale
    (58, 'bacc330d1f187ae974ca22caa59d5f4e50aca777986131269726d5193b0a4b15'),  -- 18-chibi
    (59, '184d0a7af2162e149d7fa28a08430111da5555a18d8ad852bab708e49fadf136'),  -- 19-hoodie
    (60, '0d67d1cca3ae39ed5d394a265c2c48727365ba36c851645905d2c998bbd9caa3'),  -- 20-umbrella
    (61, '0d04c5939a90283d409c9f389e1ee20c6eb6da0e44ea64370677c6814ef5ec80'),  -- 21-scarf
    (62, 'fd1e2bd65abef90e524d0a894cae1a40a18bc3d0e335267f0f8c4561cb86fd72'),  -- 22-detective
    (63, '36aa58cb8b7d059bfcfc6cf252241686b887214f569811d427621adff411f841');  -- 01-wave
