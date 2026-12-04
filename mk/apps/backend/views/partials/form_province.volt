{{ flashSession.output() }}
<form method="POST" action="{{ action }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
	<div class="mb-3">
		<b>Nama :</b>
		<input class="form-control" type="text" name="name" value="{{ province.name }}">
		<button type="submit" class="btn btn-primary">SIMPAN</button>
	</div>
</form>
{{ partial('partials/list_provinces', ['page': page, 'pages': pages, 'provinces': provinces]) }}
