
from flask import Flask
from flask_login import login_required, current_user
from backend.auth import login_manager
from backend.auth.routes import auth
from backend.auth.decorators import role_required
from flask import jsonify, render_template, request
from backend.experiment import (
    start_session,
    get_second_number,
    complete_session
)
from backend.analytics import (
    get_participant_statistics,
    get_session_progress
)
app = Flask(__name__)

app.config["SECRET_KEY"] = "test"

login_manager.init_app(app)

app.register_blueprint(auth)


@app.route("/")
@login_required
def index():
    return f"Welcome, {current_user.username}!"


@app.route("/experiment")
@login_required
@role_required("participant")
def experiment():
    return render_template("experiment.html")




@app.route("/api/experiment/start", methods=["POST"])
@login_required
@role_required("participant")
def api_start_experiment():
    session_id, first_number = start_session(current_user.id)

    return jsonify({
        "session_id": session_id,
        "first_number": first_number
    })


@app.route("/api/experiment/<int:session_id>/second")
@login_required
@role_required("participant")
def api_second_number(session_id):
    number = get_second_number(session_id, current_user.id)

    if number is None:
        return jsonify({"error": "Session not found"}), 404

    return jsonify({"second_number": number})


@app.route("/api/experiment/<int:session_id>/complete", methods=["POST"])
@login_required
@role_required("participant")
def api_complete_experiment(session_id):
    data = request.get_json(silent=True) or {}

    try:
        answers = data["answers"]
        timings = data["timings"]

        if not isinstance(answers, list) or len(answers) != 2:
            raise ValueError()

        if not all(
            isinstance(x, str) and len(x) == 8 and x.isdigit()
            for x in answers
        ):
            raise ValueError()

        if not isinstance(timings, dict):
            raise ValueError()

        for key in ("learning", "recall"):
            values = timings[key]
            if (
                not isinstance(values, list)
                or len(values) != 2
                or not all(type(x) is int and 0 <= x <= 600000 for x in values)
            ):
                raise ValueError()

    except (KeyError, TypeError, ValueError):
        return jsonify({"error": "Invalid submission"}), 400

    success = complete_session(
        session_id,
        current_user.id,
        answers,
        timings
    )

    if not success:
        return jsonify({"error": "Session not found or already completed"}), 404

    return jsonify({"message": "Experiment completed successfully"})

@app.route("/dashboard")
@login_required
@role_required("admin")
def dashboard():
    statistics = get_participant_statistics()
    progress = get_session_progress()

    return render_template(
        "dashboard.html",
        statistics=statistics,
        progress=progress
    )

if __name__ == "__main__":
    app.run(debug=True)
