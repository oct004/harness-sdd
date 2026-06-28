# tests/ — Tests unittest

> Convención del proyecto (ver `docs/conventions.md`):
>
> - Un archivo de test por módulo: `tests/test_<módulo>.py`.
> - Una clase `Test<Cosa>(unittest.TestCase)` por unidad lógica.
> - Cada test usa `tempfile.TemporaryDirectory()` cuando toca fs.
> - Nombres de test descriptivos: `test_<función>_<caso>`.
> - 1 test ↔ 1 R<n> del spec.

Esta carpeta arranca vacía. Los tests aparecen al implementar la
primera feature con `sdd: true`.