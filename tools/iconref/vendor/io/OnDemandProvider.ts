// VENDORED VERBATIM from LostCityRS/Client-TS (branch 291, commit 635441bd2e2463356b00b080e3d579faccd97941)
// source: src/io/OnDemandProvider.ts  blobSHA: 55915f18f94a0d5fbf5db8653542ffb4bacf926b
// Only this provenance header was added; file body is unmodified.
export default abstract class OnDemandProvider {
    abstract requestModel(id: number): void;
}
