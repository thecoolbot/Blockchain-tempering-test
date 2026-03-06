OUTPUT EXAMPLE 


--- Initial Blockchain ---      
========== BLOCKCHAIN ==========
--------------------------------
Index       : 0
Timestamp   : 2026-03-07T01:31:11.1103996+05:00
Transaction : Genesis Block - 22i-1765
Nonce       : 23
Prev Hash   : 0
Hash        : 1ee4eaced85a3906c5e6e97357904f953a1715a07d762a436239ef21ea119222
--------------------------------
Index       : 1
Timestamp   : 2026-03-07T01:31:11.1115569+05:00
Transaction : Alice pays Bob 765
Nonce       : 42
Prev Hash   : 1ee4eaced85a3906c5e6e97357904f953a1715a07d762a436239ef21ea119222
Hash        : da69c833a96c6731cee5fef4453161f853a83769e613817bce94562c2a44d92d
--------------------------------
Index       : 2
Timestamp   : 2026-03-07T01:31:11.1115569+05:00
Transaction : Bob pays Charlie
Nonce       : 7
Prev Hash   : da69c833a96c6731cee5fef4453161f853a83769e613817bce94562c2a44d92d
Hash        : a0d6e5c8d897137931b3dd0db423cd011f64fd89382592394b5edafcb7a60184
================================

--- Verifying Blockchain (before tampering) ---
Blockchain verification SUCCESS: all blocks are valid.

--- Tampering with Block 1 transaction ---

--- Blockchain After Tampering ---
========== BLOCKCHAIN ==========
--------------------------------
Index       : 0
Timestamp   : 2026-03-07T01:31:11.1103996+05:00
Transaction : Genesis Block - 22i-1765
Nonce       : 23
Prev Hash   : 0
Hash        : 1ee4eaced85a3906c5e6e97357904f953a1715a07d762a436239ef21ea119222
--------------------------------
Index       : 1
Timestamp   : 2026-03-07T01:31:11.1115569+05:00
Transaction : Tampered transaction!
Nonce       : 42
Prev Hash   : 1ee4eaced85a3906c5e6e97357904f953a1715a07d762a436239ef21ea119222
Hash        : da69c833a96c6731cee5fef4453161f853a83769e613817bce94562c2a44d92d
--------------------------------
Index       : 2
Timestamp   : 2026-03-07T01:31:11.1115569+05:00
Transaction : Bob pays Charlie
Nonce       : 7
Prev Hash   : da69c833a96c6731cee5fef4453161f853a83769e613817bce94562c2a44d92d
Hash        : a0d6e5c8d897137931b3dd0db423cd011f64fd89382592394b5edafcb7a60184
================================

--- Verifying Blockchain (after tampering) ---
Blockchain verification FAILED at block 1: stored hash does not match calculated hash.
