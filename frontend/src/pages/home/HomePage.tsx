import React from 'react';
import PageHeader from "../../components/pageHeader/PageHeader.tsx";

export default function HomePage(): React.ReactElement {


    return (
        <div className={"page homePage"}>
            <PageHeader title={"Welcome to the Poker Den!"} subtitle={"Try your best to beat the bot"} />
        </div>
    )
}