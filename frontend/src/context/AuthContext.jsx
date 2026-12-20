import {
  createContext,
  useContext,
  useState,
  useCallback,
  useRef,
} from "react";
import { Login as AutenticarUsuario } from "../../wailsjs/go/services/LoginService";

// ─── Constantes ──────────────────────────────────────────────
const ROLES = {
  DIRECTORA: "directora",
  ADMIN: "admin",
};

/**
 * Determina el rol del usuario según su nombre de acceso.
 * En la base de datos inicial los usuarios son: "director", "secretario" y "profesor".
 */
const determinarRol = (nombreUsuario) => {
  const nombreNormalizado = nombreUsuario.trim().toLowerCase();
  if (
    nombreNormalizado === "director" ||
    nombreNormalizado === "directora" ||
    nombreNormalizado === "admin"
  ) {
    return ROLES.DIRECTORA;
  }
  return ROLES.ADMIN;
};

// ─── Contexto ────────────────────────────────────────────────
const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [usuario, setUsuario] = useState(null); // { nombre, rol }
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState("");
  const enviandoRef = useRef(false);

  // ─── Login ───────────────────────────────────────────────
  const iniciarSesion = useCallback(async (nombreUsuario, contrasena) => {
    // Bloqueo sincrónico contra doble clic
    if (enviandoRef.current) return false;
    enviandoRef.current = true;
    setCargando(true);
    setError("");

    try {
      const esValido = await AutenticarUsuario(nombreUsuario, contrasena);

      if (!esValido) {
        setError("Usuario o contraseña incorrectos.");
        return false;
      }

      const rol = determinarRol(nombreUsuario);

      setUsuario({
        nombre: nombreUsuario,
        rol,
      });

      return true;
    } catch (err) {
      console.error("Error de conexión con el backend:", err);
      setError("No se pudo conectar con el servidor.");
      return false;
    } finally {
      enviandoRef.current = false;
      setCargando(false);
    }
  }, []);

  // ─── Logout ──────────────────────────────────────────────
  const cerrarSesion = useCallback(() => {
    setUsuario(null);
    setError("");
  }, []);

  // ─── Helpers de rol ──────────────────────────────────────
  const estaAutenticado = usuario !== null;
  const esDirectora = usuario?.rol === ROLES.DIRECTORA;

  // ─── Provider ────────────────────────────────────────────
  const valor = {
    usuario,
    cargando,
    error,
    estaAutenticado,
    esDirectora,
    iniciarSesion,
    cerrarSesion,
    setError,
    ROLES,
  };

  return <AuthContext.Provider value={valor}>{children}</AuthContext.Provider>;
}

/**
 * Hook para consumir el AuthContext.
 * Lanza un error si se usa fuera del AuthProvider.
 */
export function useAuth() {
  const contexto = useContext(AuthContext);
  if (!contexto) {
    throw new Error("useAuth debe usarse dentro de un <AuthProvider>.");
  }
  return contexto;
}

export { ROLES };
export default AuthContext;
