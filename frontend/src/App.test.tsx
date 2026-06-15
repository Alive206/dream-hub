import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";

import App from "./App";

describe("App", () => {
  it("renders login page title", () => {
    render(
      <MemoryRouter>
        <App />
      </MemoryRouter>
    );
    expect(screen.getByText("DreamHub")).toBeInTheDocument();
    expect(screen.getByText("Manage Every Dream")).toBeInTheDocument();
  });
});
