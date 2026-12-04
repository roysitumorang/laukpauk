{{ flashSession.output() }}
<form method="POST" action="{{ action }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Nama :</b>
		</div>
		<div class="col-sm-6 col-lg">
			{% if setting.id %}
			<i>{{ setting.name }}</i>
			{% else %}
			<input class="form-control" type="text" name="name" value="{{ setting.name }}">
			{% endif %}
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Nilai :</b>
		</div>
		<div class="col-sm-6 col-lg">
			<textarea class="form-control" name="value" rows="4">{{ setting.value }}</textarea>
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			
		</div>
		<div class="col-sm-6 col-lg">
			<button type="submit" class="btn btn-primary">SIMPAN</button>
		</div>
	</div>
</form>
{{ partial('partials/list_settings', ['page': page, 'pages': pages, 'settings': settings]) }}
