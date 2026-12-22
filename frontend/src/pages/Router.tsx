import {Route, Routes} from "react-router";
import {type ReactElement, type ComponentType, lazy} from "react";

//lazy import all pages
const HomePage = lazy(() => import("./home/HomePage"));

const Pages: [string, ComponentType][] = [
    ['', HomePage]
]

export default function Router(): ReactElement {

    return (
        <Routes>
            {Pages.map(([path, Element]) =>
                <Route
                    key={path}
                    path={`/${path}`}
                    element={<Element/>}
                ></Route>
            )}
        </Routes>
    )
}