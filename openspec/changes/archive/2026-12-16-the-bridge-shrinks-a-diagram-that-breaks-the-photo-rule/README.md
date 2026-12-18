# the-bridge-shrinks-a-diagram-that-breaks-the-photo-rule

A mermaid fence the bridge renders to a PNG can come out with width plus height over Telegram's photo limit of 10000, and sendPhoto answers PHOTO_INVALID_DIMENSIONS, so the bridge falls back to sending the fence as raw text. The 29-node love diagram broke it by 60 pixels (6880+3180=10060). The pipeline should scale the rendered picture down, keeping its ratio, until the sum fits, so a large diagram still arrives as a photo.
