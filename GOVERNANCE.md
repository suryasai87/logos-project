# LOGOS Project Governance

## Technical Steering Committee (TSC)

The TSC is responsible for technical oversight of the LOGOS project.

### Responsibilities
- Set technical direction and priorities
- Approve architectural decisions
- Manage release process
- Resolve technical disputes

### Membership
- Initial TSC members are the project founders
- New members nominated by existing TSC, approved by majority vote
- TSC meets monthly (publicly recorded)

## Committer Process

1. **Contributor**: Anyone who submits a patch
2. **Committer**: Granted after sustained, quality contributions
   - Nominated by existing committer
   - Approved by TSC majority
3. **TSC Member**: Committers demonstrating broad project leadership

## Release Process

- Semantic versioning (MAJOR.MINOR.PATCH)
- Release candidates: minimum 1 week soak period
- All releases signed with Sigstore
- SBOM published with each release
- Changelog generated from conventional commits

## Decision Making

- Consensus preferred
- TSC vote for unresolved disputes (simple majority)
- Technical decisions documented as ADRs (Architecture Decision Records)
