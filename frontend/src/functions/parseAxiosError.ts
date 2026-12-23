import axios from 'axios';

export interface ParsedAxiosError {
    message: string;
    status: number;
    fieldErrors?: Record<string, string>;
}

export default function parseAxiosError(err: unknown): ParsedAxiosError {

    //error was not to do with axios
    if (!axios.isAxiosError(err)) {
        return {
            message: "Something went wrong.",
            status: -1,
        };
    }

    //if we didn't get a response then we didn't reach the server
    if (!err.response) {
        return {
            message: "Can't reach the server. Please check your connection and try again.",
            status: 0,
        };
    }

    //we have a response to work with
    const { status, data } = err.response;
    if (data && typeof data === "object") {
        const body = data as Record<string, unknown>;

        /*
        The backend is allowed to give us errors in two map shapes:
            1: A single key called "error" with a value of the error message
            2: A series of keys for each invalid field with a value of what was wrong with it
                (will be sent back mainly for forms)
         */

        //option 1
        if (typeof body.error === "string") {
            return {
                message: body.error || "Something went wrong.",
                status
            };
        }

        //option 2
        const fieldErrors = Object.fromEntries(
            Object.entries(body).filter(([, v]) => typeof v === "string")
        ) as Record<string, string>;

        if (Object.keys(fieldErrors).length > 0) {
            return { message: "Please fix the highlighted fields.", fieldErrors, status };
        }
    }

    //the body of the response was unexpected
    return {
        message: `An unexpected error occurred (code: ${status})`,
        status: status,
    };
}