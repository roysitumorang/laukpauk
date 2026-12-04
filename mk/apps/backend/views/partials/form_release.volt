{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<table class="table table-striped">
		<tr>
			<td>
				Versi<br>
				<input type="text" name="version" value="{{ release.version }}" size="10" maxlength="10" placeholder="Versi">
			</td>
		</tr>
		<tr>
			<td>
				Tipe User<br>
				{% for userType in userTypes %}
				<input type="radio" name="user_type" value="{{ userType }}"{% if release.userType == userType %} checked{% endif %}> {{ userType }}&nbsp;&nbsp;
				{% endfor %}
			</td>
		</tr>
		<tr>
			<td>
				Fitur<br>
				<textarea name="features" placeholder="Fitur" cols="70" rows="10">{{ release.features }}</textarea>
			</td>
		</tr>
		<tr>
			<td>
				<a type="button" href="/admin/releases" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> KEMBALI</a>
				<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
			</td>
		</tr>
	</table>
</form>
