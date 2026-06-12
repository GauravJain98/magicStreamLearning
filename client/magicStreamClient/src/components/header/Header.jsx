import { Button, Container, Nav, Navbar } from "react-bootstrap";
import { NavLink, useNavigate } from "react-router-dom";
import useAuth from "../../hooks/useAuth";

const Header = () =>
{
  const navigate = useNavigate();
  // const [ auth, setAuth ] = useState( false );
  const { auth } = useAuth();
  return (
    <Navbar bg="dark" variant="dark" expand="lg" sticky="top" className="shadow-sm">
      <Container>
        <Navbar.Brand>
          Magic Stram
        </Navbar.Brand>
        <Navbar.Toggle aria-controls="main-navbar-nav" />
        <Navbar.Collapse>
          <Nav className="me-auto">
            <Nav.Link as={ NavLink } to="/">
              Home
            </Nav.Link>
            <Nav.Link as={ NavLink } to="/recommended">
              Reommended
            </Nav.Link>
          </Nav>
          <Nav className="ms-auto align-items-center">
            { auth ?
              <>
                <span className="me-3 text-light">
                  Hello, <strong>{ auth.first_name }</strong>
                </span>
                <Button variant="outline-light" size="sm">
                  Logout
                </Button>
              </>
              :
              <>
                <Button
                  variant="info"
                  size="sm"
                  onClick={ () => navigate( '/register' ) }
                >
                  Register
                </Button>
                <Button
                  variant="outline-info"
                  size="sm"
                  onClick={ () => navigate( '/login' ) }
                >
                  Login
                </Button>
              </>

            }
          </Nav>
        </Navbar.Collapse>
      </Container>
    </Navbar>
  );
};

export default Header;
