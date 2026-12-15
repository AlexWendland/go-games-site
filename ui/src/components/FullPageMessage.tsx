import { Link } from "react-router-dom";

type FullPageMessageProps = {
  heading: string;
  body: string;
  linkHref: string;
  linkLabel: string;
};

export function FullPageMessage({ heading, body, linkHref, linkLabel }: FullPageMessageProps) {
  return (
    <div className="max-w-2xl mx-auto px-4 py-24 text-center">
      <h1 className="text-5xl font-display text-carved mb-4">{heading}</h1>
      <p className="text-carved mb-8">{body}</p>
      <Link
        to={linkHref}
        className="inline-block bg-purple-700 hover:bg-purple-600 text-white px-6 py-2 transition-colors"
      >
        {linkLabel}
      </Link>
    </div>
  );
}
