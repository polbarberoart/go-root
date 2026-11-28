# Spec Delta

## ADDED Requirements

### Requirement: Imagen sin root

La imagen MUST ejecutar la app como un usuario que no es root, y sus imágenes de construcción y final MUST ir fijadas por etiqueta y digest.

#### Scenario: Usuario
- **WHEN** se inspecciona la imagen construida
- **THEN** su usuario no es root, ni por nombre ni por id 0
