# Spec Delta

## ADDED Requirements

### Requirement: A diagram over the photo dimension rule is scaled to fit

The bridge SHALL scale a rendered diagram down, keeping its ratio, before upload when the picture's width and height sum past Telegram's photo rule of 10000, so a large diagram still arrives as a photo. A picture within the rule passes through untouched.

#### Scenario: A wide diagram arrives as a photo

- **GIVEN** a mermaid fence drawn into a picture whose width and height sum past 10000
- **WHEN** the bridge uploads the picture
- **THEN** the picture is scaled down until the sum fits and it arrives as a photo, not as the fence's text

#### Scenario: A picture within the rule is untouched

- **GIVEN** a rendered diagram whose width and height sum within 10000
- **WHEN** the bridge uploads the picture
- **THEN** the picture passes through as it was drawn
