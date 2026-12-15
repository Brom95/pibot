## ADDED Requirements

### Requirement: The live draft carries text and drops the photos it cannot carry

The bridge SHALL keep the live draft to the blocks a draft may carry, taking out the
photo and collage blocks - the media sendRichMessageDraft refuses as new files - so
the draft is not refused and stalls. The picture SHALL ride the delivered message
through the upload pipeline instead.

#### Scenario: A draft carrying a photo is not refused

- **GIVEN** a draft whose blocks carry a photo block
- **WHEN** the draft is pushed to the chat
- **THEN** the pushed draft carries no photo or collage block and keeps its text

#### Scenario: The picture rides the delivered message

- **GIVEN** a run whose answer carries a photo
- **WHEN** the run's answer is delivered
- **THEN** the delivered message carries the photo as a file_id the bridge uploaded
