# Spec Delta

## ADDED Requirements

### Requirement: Admin selectors use complete reference data
The system SHALL load complete reference data for admin selectors and label mappings instead of a fixed truncated request.

#### Scenario: Application detail selectors include all options
- **WHEN** an authorized administrator opens application detail selectors for resources, actions, or permissions
- **THEN** the system provides the complete available options, not limited to a single fixed-size page

#### Scenario: User role assignment selectors include all options
- **WHEN** an authorized administrator assigns roles to a user
- **THEN** the system provides complete application and role options for selection and label mapping
