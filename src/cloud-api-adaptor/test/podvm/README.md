# PodVM tests

Those tests are meant to test basic PodVM business logic outside of a
Kubernetes and CAA deployment, aiming to reduce the debug cycle for
PodVM development.

## x86_64

The tests boot an existing x86_64 debug podvm image with QEMU and
control it over AF_VSOCK. They require QEMU, OVMF, KVM, and vhost-vsock.
Guest commands use SSH over AF_VSOCK. QEMU forwards the
agent-protocol-forwarder port to a dynamically selected host loopback port
for ttrpc tests.

Set `TEST_PODVM_IMAGE`, consistently with the e2e tests:

```sh
TEST_PODVM_IMAGE=podvm/build/podvm-ubuntu-amd64.qcow2 make test-podvm
```

Repeat a test to investigate intermittent failures:

```sh
TEST_PODVM_IMAGE=podvm/build/podvm-ubuntu-amd64.qcow2 \
TEST_PODVM_COUNT=20 TEST_PODVM_TIMEOUT=30m \
RUN_TESTS=TestDebugPodVM/QEMU/SystemdServices/AttestationAgent make test-podvm
```

QEMU receives the user data on an attached config drive.

Optional settings:

- `TEST_PODVM_BOOT_TIMEOUT` changes the two-minute guest boot timeout.
- `TEST_PODVM_GUEST_CID` changes the default AF_VSOCK CID of 3.
- `TEST_PODVM_CONTAINER_IMAGE` overrides the guest-pulled container image.
- `TEST_PODVM_QEMU_BINARY` selects a different QEMU executable.
- `TEST_PODVM_OVMF_CODE` and `TEST_PODVM_OVMF_VARS` override OVMF discovery.

## Azure CVMs

Note: `make test-podvm-azure` creates **billable Azure resources**.

It requires an existing resource group and a debug image. The invoker needs
permission to manage VMs, disks, NICs, public IPs, NSGs, VNets and subnets,
be able to use the image, and list regional VM sizes.

Azure delivers user data through IMDS.

For local runs, sign in with `az login`. The test uses `DefaultAzureCredential`
for both networking and VM operations, so it also supports workload identity,
managed identity and service principal credentials (`AZURE_TENANT_ID`,
`AZURE_CLIENT_ID` and `AZURE_CLIENT_SECRET`).

From `src/cloud-api-adaptor`, set the following environment variables:

```sh
export AZURE_SUBSCRIPTION_ID='<subscription-id>'
export AZURE_RESOURCE_GROUP='<resource-group>'
export AZURE_REGION='<region>'
export AZURE_IMAGE_ID='<debug-image-resource-id>'
export TEST_PODVM_RUNNER_IP='<runner-public-egress-ipv4>'
make test-podvm-azure
```

### Image

If you build a debug image yourself, you can use the Makefile in `../../azure`
to publish it to an image gallery:

```sh
pushd ../../azure
export RESOURCE_GROUP='<resource-group>'
export IMAGE_GALLERY='<image gallery>'
export IMAGE_DEFINITION='<image definition, needs to support confidential VMs>'
export IMAGE_VERSION='<image version'>
export STORAGE_ACCOUNT='<storage account>'
export CONTAINER='<storage account container>'
make -C ../podvm image-debug
cp ../podvm/build/podvm-ubuntu-amd64.qcow2
# skip OCI download and use local image
make -C azure -B -o podvm-ubuntu-amd64.qcow2 publish-image
popd
```

### Instance Size

The default size is `Standard_DC2as_v5`; override `AZURE_INSTANCE_SIZE` for
another compatible CVM size.

### Connectivity

The test assigns a public IP. Each run creates an isolated VNet, subnet and
NIC security group. The security group allows inbound TCP 22 (SSH) and 15150
(forwarder) only from the supplied `/32`.

### Cleanup

Resources are cleaned up after the test, but an aborted process can leak
resources, in this case the resource group can be deleted manually.
