package models

// OCPIProtocolVersion is single protocol version shown and implemented by both demo apps.
// i am keeping routes, discovery payloads, tests, and Swagger specifications aligned with this value.
const OCPIProtocolVersion = "2.2.1"

// OCPIProtocolVersionPath is versionspecific base path used for my prof of concept.
const OCPIProtocolVersionPath = "/ocpi/" + OCPIProtocolVersion

// OCPIProtocolVersionsPath is discovery endpoint shared by both apps.
const OCPIProtocolVersionsPath = "/ocpi/versions"
