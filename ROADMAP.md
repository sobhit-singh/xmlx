# Roadmap

This document outlines the planned development of xmlx over the next several quarters.

## Phase 1: Core Commands (Complete)

Target: v0.1.0

**Status**: ✅ Complete

### Commands
- [x] `format` - Pretty print and indent XML
- [x] `minify` - Remove unnecessary whitespace
- [x] `validate` - Check well-formedness
- [x] `stats` - Display document statistics
- [x] `tree` - Render XML hierarchy
- [x] `version` - Show version info

### Infrastructure
- [x] Modular architecture
- [x] Comprehensive tests
- [x] CI/CD pipeline
- [x] Documentation
- [ ] Performance benchmarks (tables in old docs were aspirational; removed)

## Phase 2: Advanced Commands (Complete)

Target: v0.2.0

### Commands
- [x] `xpath` - Full XPath 1.0 via antchfx/xpath
- [x] `search` - Search XML content (text, attributes, element names; regex, case control, recursive)
- [x] `diff` - Compare XML files semantically (canonical; unified/side-by-side/json)

### Features
- [x] Namespace handling in parser and stats
- [x] Recursive directory processing (search)
- [x] Glob pattern support (search)
- [ ] `extract` - Extract specific elements
- [ ] `merge` - Merge multiple XML files
- [ ] `split` - Split XML files by criteria
- [ ] `convert` - Convert XML to JSON/YAML/CSV
- [ ] `clean` - Remove empty nodes, sort attributes
- [ ] Batch processing
- [ ] XSD/DTD validation support

### Optimizations
- [ ] Object pooling for memory efficiency
- [ ] Caching layer
- [ ] Performance improvements (target: 2x faster)

## Phase 3: Interactive Features (Planned)

Target: v0.3.0  
Timeline: Q4 2026 - Q1 2027

### Interactive TUI
- [ ] BubbleTea-based interactive mode
- [ ] Interactive tree explorer with navigation
- [ ] Interactive XPath builder with live preview
- [ ] Interactive diff viewer
- [ ] Syntax highlighting
- [ ] Vim-style keybindings

### Features
- [ ] File browser
- [ ] Real-time validation feedback
- [ ] Visual element selection
- [ ] Property inspector
- [ ] Tree folding/unfolding

## Phase 4: Enterprise Features (Planned)

Target: v0.4.0+  
Timeline: 2027

### Advanced Validation
- [ ] XSD validation
- [ ] DTD validation
- [ ] RelaxNG validation
- [ ] Custom validation rules
- [ ] Schematron support

### Enterprise Integration
- [ ] SOAP support
- [ ] WSDL parsing
- [ ] EDI format conversion
- [ ] SWIFT message support
- [ ] SAP IDoc support
- [ ] HL7 medical format support

### Performance
- [ ] Parallel batch processing
- [ ] Streaming large files (> 1TB)
- [ ] Incremental parsing

### Deployment
- [ ] Docker image
- [ ] HTTP API server

## Milestone: v1.0.0 (Stable Release)

Target: 2027

### Criteria for v1.0.0
- [x] Phase 1 & 2 features complete
- [ ] 90%+ test coverage (currently ~85%)
- [ ] Performance benchmarks established
- [ ] Stable CLI API (no breaking changes)
- [ ] Production use in 3+ enterprises
- [ ] Documentation complete
- [ ] Migration guide from xmllint

## Post 1.0 Roadmap

### Plugin System (v1.1)
- [ ] Plugin discovery and loading
- [ ] Plugin API documentation
- [ ] Example plugins (DuckCreek, Guidewire, SAP, Oracle)
- [ ] Plugin marketplace

### Web Interface (v1.2)
- [ ] Web-based UI
- [ ] REST API
- [ ] WebSocket support
- [ ] Collaborative features

### Advanced Transformations (v1.3)
- [ ] XSLT support
- [ ] Custom transformation language
- [ ] Template system
- [ ] Macro system

## Development Priorities

### Current Focus (Q2-Q3 2026)
1. Performance benchmarking and optimization
2. Conversion commands (JSON, YAML, CSV)
3. Extended validation (XSD, DTD)

### Next Focus (Q4 2026)
1. Interactive TUI implementation
2. Enterprise integrations
3. Batch processing

### Future Focus (Q4 2026+)
1. Enterprise integrations
2. Deployment options
3. Advanced features

## Community Involvement

We welcome community contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

### Ways to Help

1. **Bug Reports**: Report issues you encounter
2. **Feature Requests**: Suggest improvements
3. **Code Contributions**: Submit PRs
4. **Documentation**: Improve docs and examples
5. **Testing**: Test on various platforms
6. **Performance**: Help optimize critical paths

## Breaking Changes Policy

We follow [Semantic Versioning](https://semver.org/):

- **v1.x**: No breaking changes without major version bump
- **v0.x**: Breaking changes may occur in minor versions (documented in CHANGELOG)

For more information, see the [Versioning Guide](docs/VERSIONING.md) (planned).

## Questions?

- 💬 [GitHub Discussions](https://github.com/xmlx/xmlx/discussions)
- 🐛 [GitHub Issues](https://github.com/xmlx/xmlx/issues)
- 📧 Email: roadmap@xmlx.dev

---

*Last updated: Q1 2026*  
*Next review: Q2 2026*
