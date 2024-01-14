use leptos::*;
use leptos_meta::*;
use leptos_router::*;
use crate::i18n::{use_i18n, provide_i18n_context, Locale};
use leptos_i18n::t;

#[component]
pub fn App() -> impl IntoView {
    provide_meta_context();

    provide_i18n_context();

    view! {
        <Stylesheet id="leptos" href="/pkg/leptos_start.css"/>

        <Title text="Digital Aristotle"/>

        <Router>
            <main>
                <Routes>
                    <Route path="" view=HomePage/>
                    <Route path="/*any" view=NotFound/>
                </Routes>
            </main>
        </Router>
    }
}

#[component]
fn HomePage() -> impl IntoView {
    let i18n = use_i18n();
    i18n.set_locale(Locale::fr);

    let (count, set_count) = create_signal(0);
    let on_click = move |_| set_count.update(|count| *count += 1);

    view! {
        <h1>{t!(i18n, default::title)}</h1>
        <button on:click=on_click>{t!(i18n, default::button_prompt)} ":  " {count}</button>
        <p>{t!(i18n, default::hello_world)}</p>
    }
}

#[component]
fn NotFound() -> impl IntoView {
    #[cfg(feature = "ssr")]
    {
        let resp = expect_context::<leptos_actix::ResponseOptions>();
        resp.set_status(actix_web::http::StatusCode::NOT_FOUND);
    }

    view! { <h1>"Not Found"</h1> }
}
