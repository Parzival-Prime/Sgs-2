import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import Box from "./Box";

global.fetch = jest.fn();

describe("Box Component", () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test("renders empty state when no users exist", async () => {
        (fetch).mockResolvedValueOnce({
            json: async () => [],
        });

        render(<Box />);

        expect(
            await screen.findByText("No users yet")
        ).toBeInTheDocument();
    });

    test("renders users returned from API", async () => {
        (fetch).mockResolvedValueOnce({
            json: async () => [
                {
                    id: 1,
                    name: "Divyanshu",
                },
            ],
        });

        render(<Box />);

        expect(
            await screen.findByText("Divyanshu")
        ).toBeInTheDocument();
    });

    test("updates input value", async () => {
        (fetch).mockResolvedValueOnce({
            json: async () => [],
        });

        render(<Box />);

        const input = screen.getByPlaceholderText(
            "Enter your name"
        );

        await userEvent.type(input, "Divyanshu");

        expect(input).toHaveValue("Divyanshu");
    });

    test("submits a new user", async () => {
        (fetch)
            .mockResolvedValueOnce({
                json: async () => [],
            })
            .mockResolvedValueOnce({
                ok: true,
            })
            .mockResolvedValueOnce({
                json: async () => [
                    {
                        id: 1,
                        name: "Divyanshu",
                    },
                ],
            });

        render(<Box />);

        const input =
            screen.getByPlaceholderText(
                "Enter your name"
            );

        await userEvent.type(
            input,
            "Divyanshu"
        );

        await userEvent.click(
            screen.getByText("Submit")
        );

        await waitFor(() => {
            expect(fetch).toHaveBeenCalledWith(
                "/api/users",
                expect.objectContaining({
                    method: "POST",
                })
            );
        });
    });
});