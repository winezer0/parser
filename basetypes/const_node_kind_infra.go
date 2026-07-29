package basetypes

// Infrastructure domain node kinds.
const (
	// KindModule represents an external dependency module identified uniquely
	// by the triple `(ecosystem, name, version)`.
	// Multiple imports of the same module reuse the same node.
	// Node ID convention: `module::<ecosystem>::<module-name>@<version>`.
	// Supported ecosystems include go, npm, pypi, cargo, maven, composer, gem, hex, and nuget.
	KindModule NodeKind = "module"

	// KindResource represents a Kubernetes resource object.
	// This includes deployments, services, config maps, secrets, routes,
	// cron jobs, stateful sets, daemon sets, jobs, replica sets,
	// service accounts, roles, role bindings, cluster roles,
	// cluster role bindings, namespaces, persistent volumes, and persistent volume claims.
	// Node ID convention: `k8s::<resource-kind>::<namespace>::<resource-name>`.
	// If the manifest omits a namespace, the underscore `_` is used as the default placeholder.
	// Metadata includes API version, namespace, and captured label information.
	// These nodes are extracted by the YAML parser based on `apiVersion` and `kind`.
	KindResource NodeKind = "resource"

	// KindKustomization represents a Kustomize overlay.
	// Each `kustomization.yaml` or `kustomization.yml` file in the repository maps to one node of this kind.
	// Node ID convention: `kustomize::<directory-path>`, where the path is relative to the repository root.
	// Resources, bases, components, and patch files connect through relationship edges:
	// EdgeDependsOn describes overlay-to-base dependencies, and EdgeReferences describes referenced resource files.
	KindKustomization NodeKind = "kustomization"

	// KindImage represents either a container image or an image asset.
	// The two cases are distinguished by ID prefix and metadata.
	// Container images come from Dockerfile `FROM` instructions, including external base images
	// and multi-stage build stages, as well as Kubernetes container configuration.
	// Image assets are emitted by multimodal parsers that read image files.
	// Node ID conventions:
	//
	//	external or registry image: `image::<image-name>:<tag>`, defaulting to `latest` when omitted
	//	Dockerfile build stage image: `image::stage::<file-path>::<stage-name>`
	//	image asset file: `image::asset::<file-path>`
	//
	// Container-image metadata includes repository, digest, and runtime platform.
	// Asset-file metadata includes format, width, height, file size, and hash,
	// and marks `asset_kind` as `image`.
	KindImage NodeKind = "image"
)
