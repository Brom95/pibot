## ADDED Requirements

### Requirement: The bridge delivers article images itself

The system SHALL deliver a rich message's article images by the bridge itself,
rather than asking Telegram to fetch an image address: the bridge fetches each
image with its own HTTP client, converts a vector source to raster, uploads the
raster to Telegram to a file_id, and rides that file_id in the photo block. When
the pipeline cannot deliver an image, the system SHALL drop that image and
deliver the rest of the message.

#### Scenario: A raster image at a fetchable address is delivered

- **WHEN** a photo block carries an image address the bridge fetches as a raster image
- **THEN** the bridge uploads it to a file_id and delivers the photo block carrying that file_id

#### Scenario: A vector image is converted to raster and delivered

- **WHEN** a photo block's image is a vector source (SVG)
- **THEN** the bridge converts it to raster (PNG), uploads it to a file_id, and delivers the photo block carrying that file_id

#### Scenario: An unfetchable image is dropped and the rest lands

- **WHEN** the bridge cannot fetch, convert, or upload an image
- **THEN** the system drops that photo block and delivers the rest of the rich message

#### Scenario: The transport refuses over an unfetchable image

- **WHEN** the transport refuses a rich message with "failed to get HTTP URL content"
- **THEN** the system drops the photo blocks and offers the rest of the message