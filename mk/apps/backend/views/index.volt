{{ partial('partials/header') }}
{% if currentUser is not empty %}
{{ partial('partials/top_menu') }}
<div class="app-shell">
	{{ partial('partials/left_side') }}
	<main class="app-main" id="content">
		{{ content() }}
	</main>
</div>
{% else %}
{{ content() }}
{% endif %}
{{ partial('partials/footer') }}
