CREATE DATABASE IF NOT EXISTS objetos_perdidos CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE objetos_perdidos;

CREATE TABLE usuarios (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nombre_completo VARCHAR(120) NOT NULL,
    anio_division VARCHAR(20) NOT NULL,
    email VARCHAR(120) NOT NULL UNIQUE,
    rol ENUM('estudiante', 'moderador') DEFAULT 'estudiante',
    creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE objetos_encontrados (
    id INT AUTO_INCREMENT PRIMARY KEY,
    usuario_reporta_id INT NOT NULL,
    titulo VARCHAR(100) NOT NULL,
    descripcion_publica TEXT NOT NULL,
    detalle_oculto TEXT NOT NULL,
    lugar_hallazgo VARCHAR(100) NOT NULL,
    bloque_clase VARCHAR(60) NOT NULL,
    fecha_hallazgo DATETIME NOT NULL,
    foto_url VARCHAR(255) DEFAULT '',
    estado ENUM('disponible', 'en_verificacion', 'devuelto') DEFAULT 'disponible',
    entregado_a_id INT NULL,
    creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (usuario_reporta_id) REFERENCES usuarios(id),
    FOREIGN KEY (entregado_a_id) REFERENCES usuarios(id)
);

CREATE TABLE reclamos (
    id INT AUTO_INCREMENT PRIMARY KEY,
    objeto_id INT NULL,
    usuario_reclama_id INT NOT NULL,
    descripcion_prueba TEXT NOT NULL,
    lugar_perdida VARCHAR(100) NOT NULL,
    fecha_perdida DATETIME NOT NULL,
    foto_prueba_url VARCHAR(255) DEFAULT '',
    estado ENUM('pendiente', 'aprobado', 'rechazado') DEFAULT 'pendiente',
    creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (objeto_id) REFERENCES objetos_encontrados(id),
    FOREIGN KEY (usuario_reclama_id) REFERENCES usuarios(id)
);

CREATE TABLE mensajes_chat (
    id INT AUTO_INCREMENT PRIMARY KEY,
    reclamo_id INT NOT NULL,
    emisor_id INT NOT NULL,
    contenido TEXT NOT NULL,
    enviado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (reclamo_id) REFERENCES reclamos(id),
    FOREIGN KEY (emisor_id) REFERENCES usuarios(id)
);

INSERT INTO usuarios (nombre_completo, anio_division, email, rol) VALUES
('Juan Perez', '5to 2da', 'juan.perez@escuela.edu.ar', 'estudiante'),
('Maria Gomez', '4to 1ra', 'maria.gomez@escuela.edu.ar', 'estudiante'),
('Preceptor Carlos', 'Preceptoria', 'carlos.preceptor@escuela.edu.ar', 'moderador');
