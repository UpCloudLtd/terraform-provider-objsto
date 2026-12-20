# Changelog

All notable changes to this project will be documented in this file.
See updating [Changelog example here](https://keepachangelog.com/en/1.0.0/)

## [Unreleased]

## [0.5.0]

### Added

- objsto_object: `content_type` attribute for setting the `Content-Type` of the object.

## [0.4.1]

### Fixed

- objsto_bucket_lifecycle_configuration: if `filter` data is missing from the API response when reading the lifecycle configuration, add a warning to diagnostics and set `filter` object to null to avoid value conversion error. This happens if the lifecycle configuration was created with a deprecated version of the API (PutBucketLifecycle).

## [0.4.0]

### Added:

- objsto_bucket_lifecycle_configuration: `expired_object_delete_marker` attribute in `expiration` block for setting automatic deletion of expired object delete markers.

## [0.3.0]

### Added:

- objsto_bucket_versioning resource for configuring bucket versioning settings.
- objsto_object: `version_id` attribute to store the version ID of the object.

## [0.2.2]

### Fixed

- objsto_bucket_policy: when comparing policy documents, treat wildcard `Principal` value (`"*"`) as equal to `{"AWS": ["*"]}`.
- objsto_bucket_policy: when comparing policy documents, treat string value in `Principal` field as equal to list containing that string as its only item, e.g. `{"AWS": "*"}` vs. `{"AWS": ["*"]}`.

## [0.2.1]

### Fixed

- objsto_bucket_policy: when comparing policy documents, treat string value in `Action` field as equal to list containing that string as its only item, e.g. `"s3:PutObject"` vs. `["s3:PutObject"]`.

## [0.2.0]

### Added

- objsto_bucket_cors_configuration resource for configuring CORS settings for buckets.

## [0.1.1]

### Fixed

- objsto_bucket_policy: when comparing policy documents, ignore statement action order because Minio returns actions in inconsistent order.

## [0.1.0]

### Added

- Minimal implementation of bucket, bucket policy, bucket lifecycle configuration, and object resources.

[Unreleased]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/UpCloudLtd/terraform-provider-upcloud/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/UpCloudLtd/terraform-provider-upcloud/releases/tag/v0.1.0
